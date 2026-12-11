package runtime

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/input"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
	"github.com/VintlGvard/LugoTUI/internal/render"
	"github.com/VintlGvard/LugoTUI/internal/scheduler"
	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
	"github.com/gdamore/tcell/v2"
	lua "github.com/yuin/gopher-lua"
)

var (
	ErrQuit                 = errors.New("lugotui: quit")
	ErrNoProgram            = errors.New("lugotui: runtime has no active terminal program")
	ErrMutationDuringRender = errors.New("mutation during render")
)

type GoActionFunc = func(rt *Runtime, payload map[string]any) error

type HostEvent struct {
	Action  string `json:"action"`
	Payload any    `json:"payload"`
}

type Renderer interface {
	Draw(screen tcell.Screen, rt *Runtime, diagnostic string)
}

type RendererFunc func(screen tcell.Screen, rt *Runtime, diagnostic string)

func (f RendererFunc) Draw(screen tcell.Screen, rt *Runtime, diagnostic string) {
	f(screen, rt, diagnostic)
}

type TaskResult = scheduler.TaskResult

const (
	maxHostEvents    = 256
	MaxStagedEffects = 32
)

type Effect struct {
	ID       string
	Name     string
	Action   string
	Delay    time.Duration
	Sequence []Effect
	Work     func(context.Context) (map[string]any, error)
}

type focusIntent struct {
	id     string
	strict bool
}

type closeLatch struct {
	modalID string
	epoch   uint64
	active  bool
}

type Runtime struct {
	L                                         *lua.LState
	Root                                      *widgets.Node
	Nodes                                     map[string]*widgets.Node
	treeIndex                                 *treeIndex
	State                                     map[string]*state.WidgetState
	Data                                      map[string]any
	Focus                                     string
	Theme                                     core.Theme
	baseTheme, declaredTheme                  core.Theme
	luaStyles                                 map[string]core.Style
	luaWatch                                  scriptlua.Watchers
	luaRender                                 *scriptlua.Render
	inWatch                                   bool
	themeRev                                  uint64
	Revision                                  uint64
	AnimationRevision                         uint64
	actions                                   *lua.LTable
	keymap                                    map[string]string
	effectiveKeymap                           map[string]string
	compiledKeymap                            *input.CompiledKeymap
	keyBindings                               *core.KeyBindingRegistry
	clock                                     core.Clock
	leaderKey                                 string
	chordTimeout                              time.Duration
	chord                                     input.ChordState
	spatialNav                                bool
	Staged                                    []widgets.Operation
	Events                                    []HostEvent
	modalID, PreviousFocus, dragID, hoveredID string
	focusStack                                []input.FocusFrame
	focusEpoch                                uint64
	focusLifecycle                            focusLifecycle
	focusEventDepth                           int
	selecting                                 bool
	selection                                 core.SelectionState
	selectionSource                           widgets.TextSelectionSource
	copyOnSelect                              bool
	mouseDown                                 bool
	downButton                                core.MouseButton
	lastClickX, lastClickY                    int
	lastClickButton                           core.MouseButton
	lastClickTime                             time.Time
	clickCount                                int
	backdropPress                             input.BackdropPress
	tasks                                     *scheduler.Manager
	stagedFocus                               *focusIntent
	stagedScroll                              []scrollRequest
	stagedClipboard                           *string
	ChunkName                                 string
	Clipboard                                 terminal.Clipboard
	StateObservers                            []state.Observer
	Inline                                    bool
	InlineHeight                              int
	AltScreen                                 bool
	windowUnfocused                           bool
	mouseOverride                             *bool
	title                                     string
	closed                                    bool
	inAction                                  bool
	inRender                                  bool
	buildingSlot                              bool
	memoRender                                *memoRender
	memo                                      memoCache
	actionsRev                                uint64
	observerDepth                             int
	nestedTxnErr                              error
	closeLatch                                closeLatch
	lastTxnHadEffects                         bool
	devDiagnostic                             string
	anchorDiagnostic                          string
	hasAnchors, hasCursorAnchors              bool
	hasTabs, hasTooltips                      bool
	hasVirtualLists                           bool
	layoutSizeKnown                           bool
	GoActions                                 map[string]func(*Runtime, map[string]any) error
	inlineActionKeys                          map[string]struct{}
	inlineActionsDirty                        bool
	AllowHostActions                          bool
	ViewFunc                                  func(*Runtime) *widgets.Node
	slotBuilders                              map[string]func(*Runtime) *widgets.Node
	RequestPasteFn                            func(targetID string) error
	RequestExecFn                             func(ctx context.Context, cmd *exec.Cmd, onDone func(error)) error
	RequestSuspendFn                          func(ctx context.Context, fn func() error, onDone func(error)) error
	CommandGuard                              core.CommandGuard
	stagedEffects                             []Effect
	cellBuf                                   *render.CellBuffer
	devTools                                  *devTools
	measureCache                              *layout.MeasureCache
	overlayIndex                              *widgets.OverlayIndex
	layoutValid                               bool
	lastLayoutW                               int
	lastLayoutH                               int
	screenSize                                viewportSize
	readsViewport                             bool
	lastLayoutRev                             uint64
	lastScrollDigest                          uint64
	modelRev                                  uint64
	structureRev                              uint64
	generation                                uint64
}

func (r *Runtime) Clocks() state.Clocks {
	if r == nil {
		return state.Clocks{}
	}
	return state.Clocks{
		Revision:          r.Revision,
		ModelRev:          r.modelRev,
		StructureRev:      r.structureRev,
		AnimationRevision: r.AnimationRevision,
		Generation:        r.generation,
		LastLayoutRev:     r.lastLayoutRev,
		LastScrollDigest:  r.lastScrollDigest,
		LayoutValid:       r.layoutValid,
	}
}

func (r *Runtime) isClosed() bool { return r == nil || r.closed }

func (r *Runtime) isReactive() bool { return r.ViewFunc != nil || r.luaRender != nil }

func (r *Runtime) hasLuaAction(name string) bool {
	return !r.privateSlotAction(name) && scriptlua.HasAction(r.actions, name)
}

func (r *Runtime) hasGoAction(name string) bool {
	return r.GoActions != nil && r.GoActions[name] != nil
}

func (r *Runtime) hasAction(name string) bool {
	if name == "" {
		return false
	}
	if r.privateSlotAction(name) {
		_, mounted := r.inlineActionKeys[name]
		return mounted && r.hasGoAction(name)
	}
	return r.hasLuaAction(name) || r.hasGoAction(name) || r.AllowHostActions
}

func cloneGoActions(src map[string]func(*Runtime, map[string]any) error) map[string]func(*Runtime, map[string]any) error {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]func(*Runtime, map[string]any) error, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func (r *Runtime) RegisterAction(name string, fn func(*Runtime, map[string]any) error) {
	if name == "" || fn == nil || r.privateSlotAction(name) {
		return
	}
	if r.GoActions == nil {
		r.GoActions = map[string]func(*Runtime, map[string]any) error{}
	}
	if _, inline := r.inlineActionKeys[name]; inline {
		r.inlineActionsDirty = true
		delete(r.inlineActionKeys, name)
	}
	r.GoActions[name] = fn
	r.actionsRev++
}

func (r *Runtime) ClipboardAdapter() terminal.Clipboard {
	if r.Clipboard == nil {
		r.Clipboard = terminal.NewOSC52Clipboard(nil)
	}
	return r.Clipboard
}

func (r *Runtime) Now() time.Time {
	if r != nil && r.clock != nil {
		return r.clock.Now()
	}
	return time.Now()
}

func (r *Runtime) SetClock(c core.Clock) {
	if r == nil {
		return
	}
	r.clock = c
	for i := range r.focusStack {
		frame := &r.focusStack[i]
		if frame.GuardDelay > 0 && !frame.GuardPainted {
			frame.ArmAt = r.Now().Add(frame.GuardDelay)
		}
	}
	r.chord.Clock = c
	if r.tasks != nil {
		r.tasks.SetClock(c)
	}
}

func (r *Runtime) SetLeader(key string, timeout time.Duration) {
	if r == nil || r.inRender {
		return
	}
	r.leaderKey = key
	r.chordTimeout = timeout
	r.chord.Leader = key
	r.chord.Timeout = timeout
	r.chord.Reset()
	r.recompileKeymap()
}

func (r *Runtime) PendingChord() string {
	if r == nil {
		return ""
	}
	return r.chord.Pending()
}

func (r *Runtime) ResetChord() {
	if r != nil && !r.inRender {
		r.chord.Reset()
	}
}

func (r *Runtime) ChordDeadline() time.Time {
	if r == nil {
		return time.Time{}
	}
	return r.chord.Deadline()
}

func (r *Runtime) ExpireChord(now time.Time) bool {
	if r == nil || r.buildingSlot {
		return false
	}
	return r.chord.Expire(now)
}

func (r *Runtime) recompileKeymap() {
	if r == nil {
		return
	}
	if r.keyBindings == nil {
		r.effectiveKeymap = r.keymap
	} else {
		regKm := r.keyBindings.Keymap()
		merged := make(map[string]string, len(regKm)+len(r.keymap))
		for k, v := range regKm {
			merged[k] = v
		}
		for k, v := range r.keymap {
			merged[k] = v
		}
		r.effectiveKeymap = merged
	}
	r.compiledKeymap = input.CompileKeymapStringWithLeader(r.effectiveKeymap, r.leaderKey)
}

func (r *Runtime) RegisterKeyBindings(bindings ...core.KeyBinding) {
	if r == nil || r.inRender || len(bindings) == 0 {
		return
	}
	if r.keyBindings == nil {
		r.keyBindings = core.NewKeyBindingRegistry(bindings...)
	} else {
		r.keyBindings.Register(bindings...)
	}
	r.recompileKeymap()
}

func (r *Runtime) KeyBindings() []core.KeyBinding {
	if r == nil || r.keyBindings == nil {
		return nil
	}
	return r.keyBindings.All()
}

func (r *Runtime) SetKeyBindingEnabled(action string, enabled bool) bool {
	if r == nil || r.inRender || r.keyBindings == nil {
		return false
	}
	changed := r.keyBindings.SetEnabled(action, enabled)
	if changed {
		r.recompileKeymap()
	}
	return changed
}

func (r *Runtime) notifyState(key string, oldVal, newVal any) {
	if len(r.StateObservers) == 0 {
		return
	}
	if len(r.memo.entries) != 0 {
		r.refreshAnchors()
	}
	r.observerDepth++
	defer func() { r.observerDepth-- }()
	state.Notify(r.StateObservers, key, oldVal, newVal)
}

func (r *Runtime) widgetContext() *widgets.Context {
	return r.widgetContextWithFocus(nil)
}

func (r *Runtime) widgetContextWithFocus(st *input.State) *widgets.Context {
	view := r.visualContext()
	ctx := &view
	syncOut := func() {
		r.syncWidgetContext(ctx)
		if st != nil {
			r.syncInputState(st)
		}
	}
	syncIn := func() {
		r.refreshWidgetContext(ctx)
		if st != nil {
			*st = *r.inputState()
		}
	}
	ctx.Command = func(cmd widgets.WidgetCommand) error {
		syncOut()
		var err error
		if cmd.Control != nil {
			err = r.changeControl(cmd.Control, cmd.Property, cmd.Value)
		} else {
			err = r.DispatchCommand(cmd.Command)
		}
		syncIn()
		return err
	}
	ctx.Action = func(name string, event map[string]any) error {
		syncOut()
		err := r.Action(name, event)
		syncIn()
		return err
	}
	ctx.Changed = func(n *widgets.Node, s *state.WidgetState) error {
		syncOut()
		err := r.changed(n, s)
		syncIn()
		return err
	}
	return ctx
}

func (r *Runtime) visualContext() widgets.Context {
	var ctx widgets.Context
	r.refreshWidgetContext(&ctx)
	return ctx
}

func (r *Runtime) refreshWidgetContext(ctx *widgets.Context) {
	if ctx == nil {
		return
	}
	ctx.Root = r.Root
	ctx.Nodes = r.Nodes
	ctx.Overlays = r.OverlayIndex()
	ctx.State = r.State
	ctx.Data = r.Data
	ctx.Theme = r.Theme
	ctx.Focus = r.Focus
	ctx.Hovered = r.hoveredID
	ctx.Selection = r.selection
	ctx.SelectionSource = r.selectionSource
	ctx.CopyOnSelect = r.copyOnSelect
	ctx.Revision = r.Revision
	ctx.AnimationRevision = r.AnimationRevision
	ctx.Inline = r.Inline
	ctx.Clipboard = r.Clipboard
	ctx.Clock = r.clock
	ctx.PrimitiveFlags = r
	ctx.RequestPaste = r.RequestPasteFn
	ctx.WindowUnfocused = r.windowUnfocused
}

func (r *Runtime) syncWidgetContext(ctx *widgets.Context) {
	if ctx == nil {
		return
	}
	r.Focus = ctx.Focus
	r.hoveredID = ctx.Hovered
	r.syncTextSelection(ctx)
	r.AnimationRevision = ctx.AnimationRevision
	if ctx.Clipboard != nil {
		r.Clipboard = ctx.Clipboard
	}
	if ctx.LayoutDirty {
		r.layoutValid = false
	}
}

func (r *Runtime) Items(n *widgets.Node) []any {
	ctx := widgets.Context{Data: r.Data}
	return ctx.Items(n)
}

func (r *Runtime) scrollDigest() uint64 {
	return layout.ScrollDigest(r.Root, r.State)
}

func (r *Runtime) syncLayoutText() bool {
	return layout.SyncLayoutText(r.Root, r.Data, r.State)
}

func (r *Runtime) HoveredID() string {
	if r == nil {
		return ""
	}
	return r.hoveredID
}

func (r *Runtime) ClearHover() {
	if r != nil && !r.inRender {
		r.hoveredID = ""
	}
}

func (r *Runtime) WindowFocused() bool {
	return r == nil || !r.windowUnfocused
}

func (r *Runtime) SetWindowFocused(focused bool) {
	if r == nil {
		return
	}
	r.windowUnfocused = !focused
	if !focused {
		r.ResetChord()
		r.hoveredID = ""
		if r.hasTooltips {
			r.updateTooltips(r.Now(), false)
		}
		r.clearTextSelection()
		if n := r.Nodes[r.dragID]; n != nil && n.Type == "split" {
			ctx := r.visualContext()
			st := r.inputState()
			input.CancelSplitCapture(&ctx, st)
			r.syncWidgetContext(&ctx)
			r.syncInputState(st)
		}
		if n := r.Nodes[r.dragID]; n != nil && (n.Type == "input" || n.Type == "textarea") {
			r.dragID = ""
		}
	}
}

func (r *Runtime) SetCopyOnSelect(enabled bool) {
	if r != nil && !r.inRender {
		r.copyOnSelect = enabled
	}
}

func (r *Runtime) CopySelection() (string, error) {
	if r.isClosed() {
		return "", errors.New("runtime closed")
	}
	if r.inRender {
		return "", ErrMutationDuringRender
	}
	r.refreshInputLayout()
	r.reconcileTextSelection()
	if r.selection.Empty() {
		return "", nil
	}
	n := r.Nodes[r.selection.NodeID]
	ctx := r.visualContext()
	txt := ctx.SelectedNodeText(n)
	if txt == "" {
		return "", nil
	}
	if err := r.ClipboardAdapter().Write(txt); err != nil {
		return "", err
	}
	return txt, nil
}

func (r *Runtime) Title() string {
	if r == nil {
		return ""
	}
	return r.title
}

func (r *Runtime) SetTitleState(clean string) {
	if r == nil {
		return
	}
	r.title = terminal.SanitizeTitle(clean)
}

func (r *Runtime) SetTitle(title string) {
	if r.isClosed() || r.inRender {
		return
	}
	clean := terminal.SanitizeTitle(title)
	r.title = clean
	if len(r.Events) < maxHostEvents {
		r.appendHostEvent("__title", clean)
	}
}

func (r *Runtime) SetMouseState(enabled bool) {
	if r == nil {
		return
	}
	v := enabled
	r.mouseOverride = &v
}

func (r *Runtime) SetMouse(enabled bool) {
	if r.isClosed() || r.inRender {
		return
	}
	v := enabled
	r.mouseOverride = &v
	if len(r.Events) < maxHostEvents {
		r.appendHostEvent("__mouse_mode", enabled)
	}
}

func cloneBoolPtr(v *bool) *bool {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func (r *Runtime) HasAction(name string) bool {
	return r != nil && r.hasAction(name)
}

func (r *Runtime) Exec(cmd *exec.Cmd, onDone func(error)) error {
	return r.ExecContext(context.Background(), cmd, onDone)
}

func (r *Runtime) ExecContext(ctx context.Context, cmd *exec.Cmd, onDone func(error)) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.buildingSlot {
		return ErrMutationDuringRender
	}
	if cmd == nil {
		return errors.New("lugotui: nil exec command")
	}
	if r.RequestExecFn == nil {
		return ErrNoProgram
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return r.RequestExecFn(ctx, cmd, onDone)
}

func (r *Runtime) Suspend(fn func() error, onDone func(error)) error {
	return r.SuspendContext(context.Background(), fn, onDone)
}

func (r *Runtime) SuspendContext(ctx context.Context, fn func() error, onDone func(error)) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.buildingSlot {
		return ErrMutationDuringRender
	}
	if fn == nil {
		return errors.New("lugotui: nil suspend function")
	}
	if r.RequestSuspendFn == nil {
		return ErrNoProgram
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return r.RequestSuspendFn(ctx, fn, onDone)
}

func (r *Runtime) NeedsMouseMotion() bool {
	if r.isClosed() || r.Root == nil {
		return false
	}
	if r.hasTooltips && r.needsTooltipMotion() {
		return true
	}
	for n := range widgets.VisibleNodes(r.Root) {
		if n.RawMouse != nil ||
			widgets.Str(n, "hover_fg", "") != "" ||
			widgets.Str(n, "hover_bg", "") != "" ||
			widgets.Str(n, "on_hover", "") != "" ||
			widgets.Str(n, "on_leave", "") != "" ||
			widgets.Str(n, "on_mouse", "") != "" {
			return true
		}
	}
	return false
}

func (r *Runtime) Generation() uint64 {
	if r == nil {
		return 0
	}
	return r.generation
}

func (r *Runtime) OverlayIndex() *widgets.OverlayIndex {
	if r == nil || r.Root == nil {
		return nil
	}
	sd := r.scrollDigest()
	if r.overlayIndex != nil && r.overlayIndex.Matches(r.Root, r.Revision, sd) {
		return r.overlayIndex
	}
	r.overlayIndex = widgets.BuildOverlayIndex(r.Root, r.Revision, sd)
	return r.overlayIndex
}

func (r *Runtime) ActiveModalID() string {
	if r == nil || r.Root == nil {
		return ""
	}
	return r.OverlayIndex().ActiveModalID()
}

func (r *Runtime) ApplyGuardedPaste(gen uint64, focusID, modalID, text string) (bool, error) {
	if r.isClosed() || r.generation != gen || r.Focus != focusID || r.ActiveModalID() != modalID {
		return false, nil
	}
	if text == "" {
		return false, nil
	}
	return true, r.Paste(text)
}

func (r *Runtime) InvalidateScreen() {
	if r != nil && r.cellBuf != nil {
		r.cellBuf.Invalidate()
	}
}

func (r *Runtime) Layout(w, h int) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender || r.inAction {
		return errors.New("layout is unavailable during a transaction or view render")
	}
	r.screenSize = viewportSize{max(0, w), max(0, h), true}
	r.placeLayout(r.layoutViewport())
	if r.needsFocusLayout() {
		r.ReconcileFocus()
	}
	r.prepareVirtualLists()
	return nil
}

func (r *Runtime) placeLayout(w, h int) {
	if r.measureCache == nil {
		r.measureCache = layout.NewMeasureCache()
	}
	r.placeLayoutWithCache(w, h, r.measureCache)
}

func (r *Runtime) placeLayoutWithCache(w, h int, cache *layout.MeasureCache) {
	w, h = max(0, w), max(0, h)
	r.syncLayoutText()
	r.anchorDiagnostic = ""
	if err := layout.PlaceFrame(r.Root, r.State, w, h, r.hasAnchors, cache); err != nil {
		r.anchorDiagnostic = err.Error()
	}
	r.layoutValid = true
	r.layoutSizeKnown = true
	r.lastLayoutW = w
	r.lastLayoutH = h
	r.lastLayoutRev = r.Revision
	r.lastScrollDigest = r.scrollDigest()
	r.overlayIndex = widgets.BuildOverlayIndex(r.Root, r.Revision, r.lastScrollDigest)
	if r.selection.Active && !r.selectionSource.Fits(r.Nodes[r.selection.NodeID]) {
		r.clearTextSelection()
	}
}

func (r *Runtime) SetTheme(theme core.Theme) {
	r.baseTheme = theme
	r.Theme = theme
	r.themeRev++
}

func (r *Runtime) SetBaseTheme(theme core.Theme) {
	r.baseTheme = theme
	r.Theme = r.declaredTheme.Overlay(theme)
	r.themeRev++
}

func (r *Runtime) Draw(s tcell.Screen, diagnostic string) {
	if r.isClosed() || r.inAction || r.inRender {
		return
	}
	telemetry := r.devCapture()
	var started time.Time
	var layoutElapsed time.Duration
	var metrics render.FrameMetrics
	var measure *render.FrameMetrics
	if telemetry != nil {
		started = time.Now()
		measure = &metrics
	}
	var before focusTracker
	if r.needsFocusLayout() {
		before = r.currentFocus()
	}
	w, h := r.effectiveViewport(s.Size())
	sd := r.scrollDigest()
	textChanged := r.syncLayoutText()
	if textChanged || !r.layoutValid || r.lastLayoutW != w || r.lastLayoutH != h || r.lastLayoutRev != r.Revision || r.lastScrollDigest != sd {
		r.placeLayout(w, h)
	}
	r.ReconcileFocus()
	if r.hasTooltips {
		r.updateTooltips(r.Now(), true)
		if !r.layoutValid {
			r.placeLayout(w, h)
		}
	}
	virtualDiagnostic := r.prepareVirtualLists()
	if r.cellBuf == nil {
		r.cellBuf = &render.CellBuffer{}
	}
	ctx := r.visualContext()
	if diagnostic == "" {
		diagnostic = r.anchorDiagnostic
	}
	if diagnostic == "" {
		diagnostic = virtualDiagnostic
	}
	var overlay render.OverlayPainter
	if r.DevToolsOpen() {
		overlay = r.drawDevTools
	}
	if measure != nil {
		layoutElapsed = time.Since(started)
	}
	paintedModal := render.DrawFrame(&ctx, r.cellBuf, s, w, h, diagnostic, overlay, measure)
	if r.hasCursorAnchors && r.cellBuf.CustomCursorChanged {
		if measure != nil {
			started = time.Now()
		}
		r.placeLayout(w, h)
		r.ReconcileFocus()
		r.prepareVirtualLists()
		ctx = r.visualContext()
		if measure != nil {
			layoutElapsed += time.Since(started)
		}
		paintedModal = render.DrawFrame(&ctx, r.cellBuf, s, w, h, diagnostic, overlay, measure)
	}
	if telemetry != nil {
		telemetry.recordFrame(layoutElapsed, metrics, r.devNodeCount())
	}
	if paintedModal && len(r.focusStack) > 1 {
		r.focusStack[len(r.focusStack)-1].GuardPainted = true
	}
	if r.needsFocusLayout() && r.focusLifecycle.observed == before && r.focusLifecycle.unmounted.action == "" {
		r.focusLifecycle.observed = r.currentFocus()
	}
}

func (r *Runtime) Tick(now time.Time) error {
	return r.focusEvent(func() error { return r.tick(now) })
}

func (r *Runtime) tick(now time.Time) error {
	if r.isClosed() {
		return nil
	}
	if r.buildingSlot {
		return ErrMutationDuringRender
	}
	if r.hasTooltips {
		r.refreshAnchors()
		r.updateTooltips(now, true)
	}
	ctx := r.widgetContext()
	err := primitives.Tick(ctx, now)
	r.syncWidgetContext(ctx)
	return err
}

func (r *Runtime) NeedsTick() bool {
	if r.isClosed() {
		return false
	}
	if r.hasTooltips && r.updateTooltips(r.Now(), false) {
		return true
	}
	ctx := r.visualContext()
	return primitives.NeedsTick(&ctx)
}

func (r *Runtime) String(key string, fallback ...string) string {
	if v, ok := r.Data[key].(string); ok {
		return v
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return ""
}

func (r *Runtime) Int(key string, fallback ...int) int {
	switch v := r.Data[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return 0
}

func (r *Runtime) Float(key string, fallback ...float64) float64 {
	if f, ok := core.FloatVal(r.Data[key]); ok {
		return f
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return 0
}

func (r *Runtime) Bool(key string, fallback ...bool) bool {
	if v, ok := r.Data[key].(bool); ok {
		return v
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return false
}

func (r *Runtime) Strings(key string) []string {
	switch v := r.Data[key].(type) {
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func (r *Runtime) Map(key string) map[string]any {
	if m, ok := r.Data[key].(map[string]any); ok {
		if cloned, err := core.CloneValue(m); err == nil {
			if cm, ok := cloned.(map[string]any); ok {
				return cm
			}
		}
	}
	return nil
}

func (r *Runtime) DrainEvents() []HostEvent {
	events := r.Events
	r.Events = nil
	return events
}

func (r *Runtime) EnqueueEvent(action string, payload any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if action == "" {
		return errors.New("empty event action")
	}
	if len(r.Events) >= maxHostEvents {
		return errors.New("host event queue full")
	}
	cloned, err := core.CloneValue(payload)
	if err != nil {
		return err
	}
	r.appendHostEvent(action, cloned)
	return nil
}

func (r *Runtime) Emit(action string, payload any) {
	if r.isClosed() || r.inRender || action == "" || len(r.Events) >= maxHostEvents {
		return
	}
	r.appendHostEvent(action, core.CopyValue(payload))
}

func (r *Runtime) appendHostEvent(action string, payload any) {
	r.Events = append(r.Events, HostEvent{Action: action, Payload: payload})
	if telemetry := r.devCapture(); telemetry != nil && !r.inAction {
		telemetry.recordHost(action)
	}
}

func (r *Runtime) validateTaskStart(action string, work func(context.Context) (map[string]any, error)) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.buildingSlot {
		return ErrMutationDuringRender
	}
	if work == nil {
		return protocol.Wrap(protocol.CodeValidationError, errors.New("nil task"))
	}
	if !r.hasAction(action) {
		return protocol.Wrap(protocol.CodeValidationError, fmt.Errorf("unknown action %s", action))
	}
	return nil
}

func (r *Runtime) ensureTasks() *scheduler.Manager {
	if r.tasks == nil {
		r.tasks = scheduler.NewManagerWithClock(r.clock)
	}
	return r.tasks
}

func (r *Runtime) StartTask(action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if err := r.validateTaskStart(action, work); err != nil {
		return 0, err
	}
	return r.ensureTasks().Start(action, work)
}

func (r *Runtime) StartTaskNamed(name, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if err := r.validateTaskStart(action, work); err != nil {
		return 0, err
	}
	return r.ensureTasks().StartNamed(name, action, work)
}

func (r *Runtime) StartTaskDebounced(name string, delay time.Duration, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if err := r.validateTaskStart(action, work); err != nil {
		return 0, err
	}
	return r.ensureTasks().StartDebounced(name, delay, action, work)
}

func (r *Runtime) CancelTask(id uint64) {
	if r.tasks != nil {
		r.tasks.Cancel(id)
	}
}

func (r *Runtime) CancelTaskNamed(name string) {
	if r.tasks != nil {
		r.tasks.CancelNamed(name)
	}
}

func (r *Runtime) TaskResults() <-chan TaskResult {
	if r.tasks == nil {
		return nil
	}
	return r.tasks.Results()
}

func (r *Runtime) DevDiagnostic() string {
	if r == nil {
		return ""
	}
	if r.anchorDiagnostic != "" {
		return r.anchorDiagnostic
	}
	return r.devDiagnostic
}

func (r *Runtime) syncCloseLatch() {
	if r == nil || r.inAction || !r.closeLatch.active {
		return
	}
	for _, f := range r.focusStack {
		if f.ScopeID == r.closeLatch.modalID && f.Epoch == r.closeLatch.epoch {
			return
		}
	}
	r.closeLatch = closeLatch{}
}

func (r *Runtime) requestModalClose(id, reason string) error {
	if r.isClosed() || id == "" {
		return nil
	}
	r.ReconcileFocus()
	modal := r.Nodes[id]
	if modal == nil || id != r.modalID {
		return nil
	}
	if owner := r.Nodes[modal.Cache.PopupOwner]; owner != nil {
		return r.changeControl(owner, "open", false)
	}
	onClose := widgets.Str(modal, "on_close", "")
	var onBackdrop string
	closeRequested := true
	if reason == "backdrop" {
		closeRequested = widgets.Flag(modal, "close_on_backdrop")
		onBackdrop = widgets.Str(modal, "on_backdrop_click", "")
		if !closeRequested {
			onClose = ""
		}
	}
	if !closeRequested && onBackdrop == "" {
		return nil
	}
	epoch := r.focusStack[len(r.focusStack)-1].Epoch
	latch := closeLatch{modalID: id, epoch: epoch, active: true}
	if r.closeLatch == latch {
		return nil
	}
	r.closeLatch = latch
	r.lastTxnHadEffects = false
	keepLatch := false
	defer func() {
		r.syncCloseLatch()
		if !keepLatch && r.closeLatch == latch {
			r.closeLatch = closeLatch{}
		}
	}()
	hide := closeRequested && onClose == ""
	if hide && r.isReactive() {
		r.devDiagnostic = fmt.Sprintf("modal %q closed via legacy hidden patch in ViewFunc mode without on_close", id)
	}
	err := r.dispatchModalClose(latch, reason, onBackdrop, onClose, hide)
	keepLatch = err == nil && r.lastTxnHadEffects
	return err
}

func (r *Runtime) dispatchModalClose(latch closeLatch, reason, onBackdrop, onClose string, hide bool) error {
	id := latch.modalID
	hiddenOp := func() widgets.Operation {
		return widgets.Operation{ID: id, Props: map[string]any{"hidden": true}}
	}
	if onBackdrop == "" && onClose == "" {
		r.Staged = []widgets.Operation{hiddenOp()}
		return r.Commit()
	}
	command := func(action string) core.Command {
		return core.Command{ID: action, NodeID: id, Origin: core.OriginWidget, Focus: r.Focus,
			Payload: map[string]any{"id": id, "reason": reason}}
	}
	if onBackdrop == "" {
		return r.DispatchCommand(command(onClose))
	}
	if onClose == "" && !hide {
		return r.DispatchCommand(command(onBackdrop))
	}
	backdrop := command(onBackdrop)
	closeCmd := command(onClose)
	if err := r.authorizeCommand(backdrop); err != nil {
		return err
	}
	if onClose != "" {
		if err := r.authorizeCommand(closeCmd); err != nil {
			return err
		}
	}
	if hide {
		return r.transact(func() error {
			return r.runAction(backdrop.ID, backdrop.Payload)
		}, func() error {
			for _, frame := range r.focusStack {
				if frame.ScopeID == id && frame.Epoch == latch.epoch {
					r.Staged = []widgets.Operation{hiddenOp()}
					return r.commitStagedOps()
				}
			}
			return nil
		})
	}
	return r.transact(func() error {
		if err := r.runAction(backdrop.ID, backdrop.Payload); err != nil {
			return err
		}
		return r.runAction(closeCmd.ID, closeCmd.Payload)
	}, nil)
}

func (r *Runtime) HandleTask(result TaskResult) error {
	return r.focusEvent(func() error { return r.handleTask(result) })
}

func (r *Runtime) handleTask(result TaskResult) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.buildingSlot {
		return ErrMutationDuringRender
	}
	if r.tasks == nil || !r.tasks.Take(result) {
		return nil
	}
	if result.Err != nil {
		r.closeLatch = closeLatch{}
		return result.Err
	}
	r.lastTxnHadEffects = false
	err := r.DispatchCommand(core.Command{
		ID:      result.Action,
		Origin:  core.OriginTask,
		Focus:   r.Focus,
		Payload: result.Payload,
	})
	r.syncCloseLatch()
	if r.closeLatch.active && (err != nil || !r.lastTxnHadEffects) {
		r.closeLatch = closeLatch{}
	}
	return err
}
