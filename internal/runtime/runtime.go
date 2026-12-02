package runtime

import (
	"context"
	"errors"
	"fmt"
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

var ErrQuit = errors.New("lugotui: quit")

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

type Runtime struct {
	L                              *lua.LState
	Root                           *widgets.Node
	Nodes                          map[string]*widgets.Node
	State                          map[string]*state.WidgetState
	Data                           map[string]any
	Focus                          string
	Theme                          core.Theme
	Revision                       uint64
	AnimationRevision              uint64
	actions                        *lua.LTable
	keymap                         map[string]string
	spatialNav                     bool
	Staged                         []widgets.Operation
	Events                         []HostEvent
	modalID, PreviousFocus, dragID string
	mouseDown                      bool
	tasks                          *scheduler.Manager
	stagedFocus                    *string
	ChunkName                      string
	Clipboard                      terminal.Clipboard
	StateObservers                 []state.Observer
	Inline                         bool
	InlineHeight                   int
	AltScreen                      bool
	closed                         bool
	inAction                       bool
	GoActions                      map[string]func(*Runtime, map[string]any) error
	inlineActionKeys               map[string]struct{}
	AllowHostActions               bool
	ViewFunc                       func(*Runtime) *widgets.Node
	CommandGuard                   core.CommandGuard
	stagedEffects                  []Effect
	cellBuf                        *render.CellBuffer
	layoutValid                    bool
	lastLayoutW                    int
	lastLayoutH                    int
	lastLayoutRev                  uint64
	lastScrollDigest               uint64
	modelRev                       uint64
	structureRev                   uint64
	generation                     uint64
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

func (r *Runtime) hasLuaAction(name string) bool {
	return scriptlua.HasAction(r.actions, name)
}

func (r *Runtime) hasGoAction(name string) bool {
	return r.GoActions != nil && r.GoActions[name] != nil
}

func (r *Runtime) hasAction(name string) bool {
	if name == "" {
		return false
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
	if name == "" || fn == nil {
		return
	}
	if r.GoActions == nil {
		r.GoActions = map[string]func(*Runtime, map[string]any) error{}
	}
	delete(r.inlineActionKeys, name)
	r.GoActions[name] = fn
}

func (r *Runtime) ClipboardAdapter() terminal.Clipboard {
	if r.Clipboard == nil {
		r.Clipboard = terminal.NewOSC52Clipboard(nil)
	}
	return r.Clipboard
}

func (r *Runtime) notifyState(key string, oldVal, newVal any) {
	state.Notify(r.StateObservers, key, oldVal, newVal)
}

func (r *Runtime) widgetContext() *widgets.Context {
	return r.widgetContextWithFocus(nil)
}

func (r *Runtime) widgetContextWithFocus(st *input.State) *widgets.Context {
	var ctx *widgets.Context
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
	ctx = &widgets.Context{
		Root:              r.Root,
		Nodes:             r.Nodes,
		State:             r.State,
		Data:              r.Data,
		Theme:             r.Theme,
		Focus:             r.Focus,
		Revision:          r.Revision,
		AnimationRevision: r.AnimationRevision,
		Clipboard:         r.Clipboard,
		Text:              r.text,
		Items:             r.Items,
	}
	ctx.Command = func(cmd core.Command) error {
		syncOut()
		err := r.DispatchCommand(cmd)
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

func (r *Runtime) refreshWidgetContext(ctx *widgets.Context) {
	if ctx == nil {
		return
	}
	ctx.Root = r.Root
	ctx.Nodes = r.Nodes
	ctx.State = r.State
	ctx.Data = r.Data
	ctx.Theme = r.Theme
	ctx.Focus = r.Focus
	ctx.Revision = r.Revision
	ctx.AnimationRevision = r.AnimationRevision
	ctx.Clipboard = r.Clipboard
}

func (r *Runtime) syncWidgetContext(ctx *widgets.Context) {
	if ctx == nil {
		return
	}
	r.Focus = ctx.Focus
	r.AnimationRevision = ctx.AnimationRevision
	if ctx.Clipboard != nil {
		r.Clipboard = ctx.Clipboard
	}
	if ctx.LayoutDirty {
		r.layoutValid = false
	}
}

func (r *Runtime) text(n *widgets.Node) string {
	if key := widgets.Str(n, "bind", ""); key != "" {
		if v, ok := r.Data[key].(string); ok {
			return v
		}
	}
	return widgets.Str(n, "text", "")
}

func (r *Runtime) Items(n *widgets.Node) []any {
	if key := widgets.Str(n, "source", ""); key != "" {
		if a, ok := r.Data[key].([]any); ok {
			return a
		}
	}
	a, _ := n.Props["items"].([]any)
	return a
}

func (r *Runtime) scrollDigest() uint64 {
	return layout.ScrollDigest(r.Root, r.State)
}

func (r *Runtime) syncLayoutText() bool {
	return layout.SyncLayoutText(r.Root, r.Data)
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
	w, h = max(0, w), max(0, h)
	r.syncLayoutText()
	layout.Layout(r.Root, w, h)
	layout.ApplyScroll(r.Root, r.State)
	r.layoutValid = true
	r.lastLayoutW = w
	r.lastLayoutH = h
	r.lastLayoutRev = r.Revision
	r.lastScrollDigest = r.scrollDigest()
	return nil
}

func (r *Runtime) Draw(s tcell.Screen, diagnostic string) {
	w, h := s.Size()
	if r.Inline && r.InlineHeight > 0 && r.InlineHeight < h {
		h = r.InlineHeight
	}
	sd := r.scrollDigest()
	textChanged := r.syncLayoutText()
	if textChanged || !r.layoutValid || r.lastLayoutW != w || r.lastLayoutH != h || r.lastLayoutRev != r.Revision || r.lastScrollDigest != sd {
		_ = r.Layout(w, h)
	}
	r.ReconcileFocus()
	if r.cellBuf == nil {
		r.cellBuf = &render.CellBuffer{}
	}
	render.Draw(r.widgetContext(), r.cellBuf, s, w, h, diagnostic)
}

func (r *Runtime) Tick(now time.Time) error {
	if r.isClosed() {
		return nil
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
	return primitives.NeedsTick(r.widgetContext())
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
	r.Events = append(r.Events, HostEvent{Action: action, Payload: cloned})
	return nil
}

func (r *Runtime) Emit(action string, payload any) {
	if r.isClosed() || action == "" || len(r.Events) >= maxHostEvents {
		return
	}
	r.Events = append(r.Events, HostEvent{Action: action, Payload: core.CopyValue(payload)})
}

func (r *Runtime) validateTaskStart(action string, work func(context.Context) (map[string]any, error)) error {
	if r.isClosed() {
		return errors.New("runtime closed")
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
		r.tasks = scheduler.NewManager()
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

func (r *Runtime) HandleTask(result TaskResult) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.tasks == nil || !r.tasks.Take(result) {
		return nil
	}
	if result.Err != nil {
		return result.Err
	}
	return r.DispatchCommand(core.Command{
		ID:      result.Action,
		Origin:  core.OriginTask,
		Focus:   r.Focus,
		Payload: result.Payload,
	})
}
