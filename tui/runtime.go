package tui

import (
	"context"
	"errors"
	"os/exec"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/assets"
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/runtime"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type Runtime struct{ runtime *runtime.Runtime }

func Load(source string) (*Runtime, error) { return LoadNamed(source, "") }

func LoadNamed(source, name string) (*Runtime, error) {
	r, err := runtime.LoadNamed(source, name)
	if err != nil {
		return nil, err
	}
	return &Runtime{runtime: r}, nil
}

func wrapGoActions(actions map[string]ActionHandler, wrapRuntime func(*runtime.Runtime) *Runtime) map[string]func(*runtime.Runtime, map[string]any) error {
	if len(actions) == 0 {
		return nil
	}
	goActions := make(map[string]func(*runtime.Runtime, map[string]any) error, len(actions))
	for name, fn := range actions {
		if fn == nil {
			continue
		}
		fnCopy := fn
		goActions[name] = func(er *runtime.Runtime, payload map[string]any) error {
			return fnCopy(wrapRuntime(er), payload)
		}
	}
	return goActions
}

func LoadView(root *Node, opts ...Option) (*Runtime, error) {
	var o Options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	if len(o.Slots) != 0 {
		return nil, errors.New("WithSlot requires a Lua view source")
	}
	var rt *Runtime
	wrapRuntime := func(er *runtime.Runtime) *Runtime {
		if rt == nil || rt.runtime != er {
			rt = &Runtime{runtime: er}
		}
		return rt
	}
	goActions := wrapGoActions(o.Actions, wrapRuntime)
	r, err := runtime.LoadNode(root, o.InitialData, goActions, o.AllowHostActions || o.OnEvent != nil)
	if err != nil {
		return nil, err
	}
	rt = &Runtime{runtime: r}
	applyOptionsToRuntime(rt, o)
	return rt, nil
}

func LoadViewFunc(fn ViewFunc, opts ...Option) (*Runtime, error) {
	if fn == nil {
		return nil, errors.New("nil view function")
	}
	var o Options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	if len(o.Slots) != 0 {
		return nil, errors.New("WithSlot requires a Lua view source")
	}
	var rt *Runtime
	wrapRuntime := func(er *runtime.Runtime) *Runtime {
		if rt == nil || rt.runtime != er {
			rt = &Runtime{runtime: er}
		}
		return rt
	}
	goActions := wrapGoActions(o.Actions, wrapRuntime)
	r, err := runtime.LoadViewFunc(func(er *runtime.Runtime) *widgets.Node {
		return fn(wrapRuntime(er))
	}, o.InitialData, goActions, o.AllowHostActions || o.OnEvent != nil)
	if err != nil {
		return nil, err
	}
	rt = &Runtime{runtime: r}
	applyOptionsToRuntime(rt, o)
	return rt, nil
}

func Demo() string { return assets.DemoSource }

func (r *Runtime) Revision() uint64 { return r.runtime.Revision }

func (r *Runtime) Memo(key string, build func() *Node) *Node {
	r.requireOutsideSlotBuild()
	return r.runtime.Memo(key, build)
}

func (r *Runtime) requireOutsideSlotBuild() {
	if r != nil && r.runtime != nil && r.runtime.BuildingSlot() {
		panic(runtime.ErrMutationDuringRender)
	}
}

func (r *Runtime) ViewportSize() (int, int) { return r.runtime.ViewportSize() }

func (r *Runtime) Breakpoint() string { return r.runtime.Breakpoint() }

func (r *Runtime) Resize(w, h int) error { return r.runtime.Resize(w, h) }

func (r *Runtime) Focus() string { return r.runtime.Focus }

func (r *Runtime) HoveredID() string { return r.runtime.HoveredID() }

func (r *Runtime) SetFocus(id string) error { return r.runtime.SetFocus(id) }

func (r *Runtime) FocusDirection(dir string) bool { return r.runtime.FocusDirection(dir) }

func (r *Runtime) FocusNext() string { return r.runtime.FocusNext() }

func (r *Runtime) FocusPrev() string { return r.runtime.FocusPrev() }

func (r *Runtime) SetClock(c Clock) {
	r.requireOutsideSlotBuild()
	r.runtime.SetClock(c)
}

func (r *Runtime) SetLeader(key string, timeout time.Duration) { r.runtime.SetLeader(key, timeout) }

func (r *Runtime) PendingChord() string { return r.runtime.PendingChord() }

func (r *Runtime) ResetChord() { r.runtime.ResetChord() }

func (r *Runtime) RegisterKeyBindings(bindings ...KeyBinding) {
	r.runtime.RegisterKeyBindings(bindings...)
}

func (r *Runtime) KeyBindings() []KeyBinding { return r.runtime.KeyBindings() }

func (r *Runtime) SetKeyBindingEnabled(action string, enabled bool) bool {
	return r.runtime.SetKeyBindingEnabled(action, enabled)
}

func (r *Runtime) Theme() Theme { return r.runtime.Theme }

func (r *Runtime) SetTheme(theme Theme) {
	r.requireOutsideSlotBuild()
	r.runtime.SetTheme(theme)
}

func (r *Runtime) Clipboard() Clipboard {
	r.requireOutsideSlotBuild()
	return r.runtime.ClipboardAdapter()
}

func (r *Runtime) SetClipboard(c Clipboard) {
	r.requireOutsideSlotBuild()
	r.runtime.Clipboard = c
}

func (r *Runtime) AddStateObserver(obs StateObserver) {
	r.requireOutsideSlotBuild()
	if obs != nil {
		r.runtime.StateObservers = append(r.runtime.StateObservers, obs)
	}
}

func (r *Runtime) SetCommandGuard(guard CommandGuard) {
	if r != nil && r.runtime != nil {
		r.requireOutsideSlotBuild()
		r.runtime.SetCommandGuard(guard)
	}
}

func (r *Runtime) StageEffect(eff Effect) error {
	return r.runtime.StageEffect(eff)
}

func (r *Runtime) SetInline(inline bool, height int) {
	r.requireOutsideSlotBuild()
	r.runtime.Inline = inline
	r.runtime.InlineHeight = height
	r.runtime.AltScreen = !inline
}

func (r *Runtime) Inline() (bool, int) { return r.runtime.Inline, r.runtime.InlineHeight }

func (r *Runtime) SetAltScreen(alt bool) {
	r.requireOutsideSlotBuild()
	r.runtime.AltScreen = alt
	r.runtime.Inline = !alt
}

func (r *Runtime) AltScreen() bool { return r.runtime.AltScreen }

func (r *Runtime) Root() *Node { return copyNode(r.runtime.Root) }

func (r *Runtime) WindowFocused() bool { return r.runtime.WindowFocused() }

func (r *Runtime) SetMouse(enabled bool) { r.runtime.SetMouse(enabled) }

func (r *Runtime) SetTitle(title string) { r.runtime.SetTitle(title) }

func (r *Runtime) Title() string { return r.runtime.Title() }

func (r *Runtime) DevDiagnostic() string { return r.runtime.DevDiagnostic() }

func (r *Runtime) Selection() SelectionState { return r.runtime.Selection() }

func (r *Runtime) ClearSelection() { r.runtime.ClearSelection() }

func (r *Runtime) SetCopyOnSelect(enabled bool) { r.runtime.SetCopyOnSelect(enabled) }

func (r *Runtime) CopySelection() (string, error) { return r.runtime.CopySelection() }

func (r *Runtime) Node(id string) *Node { return copyNode(r.runtime.Nodes[id]) }

func (r *Runtime) Model(key string) any { return core.CopyValue(r.runtime.Data[key]) }

func (r *Runtime) Set(key string, value any) error {
	return r.runtime.Set(key, value)
}

func (r *Runtime) Update(patch map[string]any) error {
	return r.runtime.Update(patch)
}

func (r *Runtime) Batch(fn func() error) error {
	return r.runtime.Batch(fn)
}

func (r *Runtime) String(key string, fallback ...string) string {
	return r.runtime.String(key, fallback...)
}

func (r *Runtime) Int(key string, fallback ...int) int {
	return r.runtime.Int(key, fallback...)
}

func (r *Runtime) Float(key string, fallback ...float64) float64 {
	return r.runtime.Float(key, fallback...)
}

func (r *Runtime) Bool(key string, fallback ...bool) bool {
	return r.runtime.Bool(key, fallback...)
}

func (r *Runtime) Strings(key string) []string {
	return r.runtime.Strings(key)
}

func (r *Runtime) Map(key string) map[string]any {
	return r.runtime.Map(key)
}

func (r *Runtime) AddInt(key string, delta int) error {
	return r.runtime.AddInt(key, delta)
}

func (r *Runtime) ToggleBool(key string) error {
	return r.runtime.ToggleBool(key)
}

func (r *Runtime) Toggle(key string) bool {
	return r.runtime.Toggle(key)
}

func (r *Runtime) Quit() error {
	return r.runtime.Quit()
}

func (r *Runtime) On(action string, handler ActionHandler) *Runtime {
	r.requireOutsideSlotBuild()
	if handler == nil {
		return r
	}
	r.runtime.RegisterAction(action, func(er *runtime.Runtime, payload map[string]any) error {
		target := r
		if er != nil && er != r.runtime {
			target = &Runtime{runtime: er}
		}
		return handler(target, payload)
	})
	return r
}

func (r *Runtime) Emit(action string, payload any) {
	if r == nil || r.runtime == nil {
		return
	}
	r.runtime.Emit(action, payload)
}

func (r *Runtime) ReconcileTree(root *Node) error {
	return r.runtime.ReconcileTree(root)
}

func (r *Runtime) State(id string) WidgetState {
	s := r.runtime.State[id]
	if s == nil {
		return WidgetState{}
	}
	return WidgetState{
		Value:    s.Value,
		Cursor:   s.Cursor,
		Anchor:   s.Anchor,
		Scroll:   s.Scroll,
		ScrollX:  s.ScrollX,
		Selected: s.Selected,
		Undo:     append([]string(nil), s.Undo...),
		Redo:     append([]string(nil), s.Redo...),
	}
}

func (r *Runtime) EditorSpans(id string) []EditorSpan {
	return r.runtime.EditorSpans(id)
}

func (r *Runtime) BeginFormValidation(id string) (string, error) {
	return r.runtime.BeginFormValidation(id)
}

func (r *Runtime) ApplyFormValidation(id, ticket string, messages map[string]string) (bool, error) {
	return r.runtime.ApplyFormValidation(id, ticket, messages)
}

func (r *Runtime) ScrollTo(id string, offset ...int) error {
	return r.runtime.ScrollTo(id, offset...)
}

func (r *Runtime) ScrollToBottom(id string) error { return r.runtime.ScrollToBottom(id) }

func (r *Runtime) ScrollToIndex(id string, index int) error {
	return r.runtime.ScrollToIndex(id, index)
}
func (r *Runtime) IsAtBottom(id string) bool { return r.runtime.IsAtBottom(id) }

func (r *Runtime) Action(name string, event map[string]any) error {
	return r.runtime.Action(name, event)
}

func (r *Runtime) Patch(id string, props map[string]any) error { return r.runtime.Patch(id, props) }

func (r *Runtime) Replace(id string, subtree *Node) error { return r.runtime.Replace(id, subtree) }

func (r *Runtime) ApplyJSON(data []byte) error { return r.runtime.ApplyJSON(data) }

func (r *Runtime) Reload(source string) (*Runtime, error) {
	next, err := r.runtime.Reload(source)
	if err != nil {
		return nil, err
	}
	return &Runtime{runtime: next}, nil
}

func (r *Runtime) ReloadNamed(source, name string) (*Runtime, error) {
	next, err := r.runtime.ReloadNamed(source, name)
	if err != nil {
		return nil, err
	}
	return &Runtime{runtime: next}, nil
}

func (r *Runtime) Close() {
	r.requireOutsideSlotBuild()
	r.runtime.Close()
}

func (r *Runtime) Draw(screen tcell.Screen, diagnostic string) { r.runtime.Draw(screen, diagnostic) }

func (r *Runtime) Layout(w, h int) error { return r.runtime.Layout(w, h) }

func (r *Runtime) Key(event *tcell.EventKey) error { return r.runtime.Key(event) }

func (r *Runtime) Mouse(event *tcell.EventMouse) error { return r.runtime.Mouse(event) }

func (r *Runtime) Paste(text string) error { return r.runtime.Paste(text) }

func (r *Runtime) NeedsTick() bool {
	r.requireOutsideSlotBuild()
	return r.runtime.NeedsTick()
}

func (r *Runtime) Tick(now time.Time) error { return r.runtime.Tick(now) }

func (r *Runtime) AgentReply(data []byte) []byte {
	r.requireOutsideSlotBuild()
	return r.runtime.AgentReply(data)
}

func (r *Runtime) Snapshot() ([]byte, error) { return r.runtime.Snapshot() }

func (r *Runtime) ReconcileFocus() {
	r.requireOutsideSlotBuild()
	r.runtime.ReconcileFocus()
}

func (r *Runtime) CancelTask(id uint64) {
	r.requireOutsideSlotBuild()
	r.runtime.CancelTask(id)
}

func (r *Runtime) CancelTaskNamed(name string) {
	r.requireOutsideSlotBuild()
	r.runtime.CancelTaskNamed(name)
}

func (r *Runtime) StartTask(action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	return r.runtime.StartTask(action, work)
}

func (r *Runtime) StartTaskNamed(name, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	return r.runtime.StartTaskNamed(name, action, work)
}

func (r *Runtime) StartTaskDebounced(name string, delay time.Duration, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	return r.runtime.StartTaskDebounced(name, delay, action, work)
}

func (r *Runtime) TaskResults() <-chan TaskResult {
	r.requireOutsideSlotBuild()
	return r.runtime.TaskResults()
}

func (r *Runtime) HandleTask(result TaskResult) error { return r.runtime.HandleTask(result) }

func (r *Runtime) Exec(cmd *exec.Cmd, onDone func(error)) error {
	return r.runtime.Exec(cmd, onDone)
}

func (r *Runtime) ExecContext(ctx context.Context, cmd *exec.Cmd, onDone func(error)) error {
	return r.runtime.ExecContext(ctx, cmd, onDone)
}

func (r *Runtime) Suspend(fn func() error, onDone func(error)) error {
	return r.runtime.Suspend(fn, onDone)
}

func (r *Runtime) SuspendContext(ctx context.Context, fn func() error, onDone func(error)) error {
	return r.runtime.SuspendContext(ctx, fn, onDone)
}

func (r *Runtime) DrainEvents() []HostEvent {
	r.requireOutsideSlotBuild()
	return r.runtime.DrainEvents()
}

func (r *Runtime) Items(node *Node) []any {
	if node == nil {
		return nil
	}
	items := r.runtime.Items(node)
	if items == nil {
		return nil
	}
	if copied, ok := core.CopyValue(items).([]any); ok {
		return copied
	}
	return nil
}

func copyNode(node *Node) *Node {
	if node == nil {
		return nil
	}
	dup := &Node{Type: node.Type, ID: node.ID, Rect: node.Rect, Clip: node.Clip}
	if node.Props != nil {
		if copied, ok := core.CopyValue(node.Props).(map[string]any); ok {
			dup.Props = copied
		}
	}
	for _, child := range node.Children {
		dup.Children = append(dup.Children, copyNode(child))
	}
	return dup
}
