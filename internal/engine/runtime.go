package engine

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/assets"
	"github.com/VintlGvard/LugoTUI/internal/input"
	"github.com/VintlGvard/LugoTUI/internal/render"
	"github.com/VintlGvard/LugoTUI/internal/scheduler"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	lua "github.com/yuin/gopher-lua"
)

var ErrQuit = errors.New("lugotui: quit")

type GoActionFunc = func(rt *Runtime, payload map[string]any) error

type Runtime struct {
	L                              *lua.LState
	Root                           *Node
	Nodes                          map[string]*Node
	State                          map[string]*WidgetState
	Data                           map[string]any
	Focus                          string
	Theme                          Theme
	Revision                       uint64
	AnimationRevision              uint64
	actions                        *lua.LTable
	keymap                         map[string]string
	spatialNav                     bool
	Staged                         []Operation
	Events                         []HostEvent
	modalID, PreviousFocus, dragID string
	mouseDown                      bool
	tasks                          *scheduler.Manager
	stagedFocus                    *string
	ChunkName                      string
	Clipboard                      Clipboard
	StateObservers                 []StateObserver
	Inline                         bool
	InlineHeight                   int
	AltScreen                      bool
	closed                         bool
	inAction                       bool
	GoActions                      map[string]func(*Runtime, map[string]any) error
	inlineActionKeys               map[string]struct{}
	AllowHostActions               bool
	ViewFunc                       func(*Runtime) *Node
	cellBuf                        *render.CellBuffer
	layoutValid                    bool
	lastLayoutW                    int
	lastLayoutH                    int
	lastLayoutRev                  uint64
	lastScrollDigest               uint64
}

type HostEvent struct {
	Action  string `json:"action"`
	Payload any    `json:"payload"`
}

func (r *Runtime) isClosed() bool { return r == nil || r.closed }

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

func (r *Runtime) hasLuaAction(name string) bool {
	return r.actions != nil && r.actions.RawGetString(name).Type() == lua.LTFunction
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

func Load(source string) (*Runtime, error) { return loadRuntime(source, "", nil) }

func LoadNamed(source, chunkName string) (*Runtime, error) {
	return loadRuntime(source, chunkName, nil)
}

func LoadWithConfig(source, chunkName string, initialData map[string]any, goActions map[string]func(*Runtime, map[string]any) error, allowHostActions bool) (*Runtime, error) {
	var seed *Runtime
	if len(initialData) > 0 || len(goActions) > 0 || allowHostActions {
		seed = &Runtime{
			Data:             cloneData(initialData),
			ChunkName:        chunkName,
			AltScreen:        true,
			GoActions:        cloneGoActions(goActions),
			AllowHostActions: allowHostActions,
		}
	}
	return loadRuntime(source, chunkName, seed)
}

func LoadNode(root *Node, data map[string]any, goActions map[string]func(*Runtime, map[string]any) error, allowHostActions bool) (*Runtime, error) {
	if root == nil {
		return nil, errors.New("view root is nil")
	}
	if err := checkTreeShape(root); err != nil {
		return nil, err
	}
	clonedRoot := cloneNode(root)
	AutoAssignIDs(clonedRoot)
	r := &Runtime{
		Root:             clonedRoot,
		State:            map[string]*WidgetState{},
		Data:             cloneData(data),
		ChunkName:        "<go>",
		AltScreen:        true,
		GoActions:        cloneGoActions(goActions),
		AllowHostActions: allowHostActions,
	}
	if err := r.bindInlineActions(clonedRoot); err != nil {
		return nil, err
	}
	if err := sanitizeGoTreeProps(clonedRoot); err != nil {
		return nil, err
	}
	nodes, err := validateTree(clonedRoot)
	if err != nil {
		return nil, err
	}
	r.Nodes = nodes
	if err := r.validateActions(); err != nil {
		return nil, err
	}
	r.restore(nil)
	if err := ValidateModel(r.Data); err != nil {
		return nil, err
	}
	return r, nil
}

func LoadViewFunc(viewFn func(*Runtime) *Node, data map[string]any, goActions map[string]func(*Runtime, map[string]any) error, allowHostActions bool) (*Runtime, error) {
	if viewFn == nil {
		return nil, errors.New("view function is nil")
	}
	r := &Runtime{
		Nodes:            map[string]*Node{},
		State:            map[string]*WidgetState{},
		Data:             cloneData(data),
		ChunkName:        "<go-view>",
		AltScreen:        true,
		GoActions:        cloneGoActions(goActions),
		AllowHostActions: allowHostActions,
		ViewFunc:         viewFn,
	}
	root := viewFn(r)
	if root == nil {
		return nil, errors.New("view function returned nil root")
	}
	if err := r.reconcileRoot(root); err != nil {
		return nil, err
	}
	return r, nil
}

func sanitizeGoTreeProps(root *Node) error {
	for node := range ordered(root) {
		for key, value := range node.Props {
			cloned, err := cloneValue(value, 0)
			if err != nil {
				return &nodeError{NodeID: node.ID, NodeType: node.Type, NodeRef: node, Property: key, Err: err}
			}
			node.Props[key] = cloned
		}
	}
	return nil
}

func (r *Runtime) reconcileRoot(next *Node) error {
	return r.reconcileWithPrevious(next, r)
}

func (r *Runtime) reconcileWithPrevious(next *Node, prev *Runtime) error {
	if next == nil {
		return errors.New("nil view root")
	}
	if err := checkTreeShape(next); err != nil {
		return err
	}
	cloned := cloneNode(next)
	AutoAssignIDs(cloned)
	candidate := *r
	candidate.GoActions = cloneGoActions(r.GoActions)
	if err := candidate.bindInlineActions(cloned); err != nil {
		return err
	}
	if err := sanitizeGoTreeProps(cloned); err != nil {
		return err
	}
	ids, err := validateTree(cloned)
	if err != nil {
		return err
	}
	candidate.Root = cloned
	if err := candidate.validateActions(); err != nil {
		return err
	}
	candidate.Nodes = ids
	candidate.State = map[string]*WidgetState{}
	candidate.Data = cloneData(r.Data)
	candidate.restore(prev)
	if err := ValidateModel(candidate.Data); err != nil {
		return err
	}
	candidate.ReconcileFocus()
	baseRev := r.Revision
	if prev != nil {
		baseRev = prev.Revision
	}
	candidate.Revision = baseRev + 1
	candidate.layoutValid = false
	*r = candidate
	return nil
}

func (r *Runtime) syncBoundWidgets() {
	for id, n := range r.Nodes {
		if n.Type == "input" || n.Type == "textarea" {
			if key := str(n, "bind", ""); key != "" {
				s := r.State[id]
				if s == nil {
					continue
				}
				raw, exists := r.Data[key]
				if !exists || raw == nil {
					if s.Value != "" {
						s.Value = ""
						s.Cursor = 0
						s.Anchor = -1
					}
				} else if v, ok := raw.(string); ok && v != s.Value {
					s.Value = v
					s.Cursor = max(0, min(s.Cursor, len(graphemes(v))))
					s.Anchor = -1
				}
			}
		}
	}
}

func (r *Runtime) ReconcileTree(next *Node) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	return r.reconcileRoot(next)
}

func (r *Runtime) snapshotBoundStates() map[string]*WidgetState {
	if r.ViewFunc == nil {
		return nil
	}
	var snap map[string]*WidgetState
	for id, n := range r.Nodes {
		if (n.Type == "input" || n.Type == "textarea") && str(n, "bind", "") != "" && r.State[id] != nil {
			if snap == nil {
				snap = make(map[string]*WidgetState)
			}
			snap[id] = cloneWidgetState(r.State[id])
		}
	}
	return snap
}

func (r *Runtime) restoreBoundStates(snap map[string]*WidgetState) {
	for id, s := range snap {
		r.State[id] = s
	}
}

func (r *Runtime) Set(key string, value any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if key == "" {
		return errors.New("empty model key")
	}
	cloned, err := cloneValue(value, 0)
	if err != nil {
		return err
	}
	if r.inAction {
		if cloned == nil {
			delete(r.Data, key)
		} else {
			r.Data[key] = cloned
		}
		return nil
	}
	oldVal, existed := r.Data[key]
	if cloned == nil {
		delete(r.Data, key)
	} else {
		r.Data[key] = cloned
	}
	if err := ValidateModel(r.Data); err != nil {
		if existed {
			r.Data[key] = oldVal
		} else {
			delete(r.Data, key)
		}
		return err
	}
	boundSnap := r.snapshotBoundStates()
	r.syncBoundWidgets()
	if r.ViewFunc != nil {
		if err := r.reconcileRoot(r.ViewFunc(r)); err != nil {
			if existed {
				r.Data[key] = oldVal
			} else {
				delete(r.Data, key)
			}
			r.restoreBoundStates(boundSnap)
			return err
		}
	} else {
		r.Revision++
		r.layoutValid = false
	}
	if !existed || !equalDataVal(oldVal, cloned) {
		r.notifyState(key, oldVal, cloned)
	}
	return nil
}

func (r *Runtime) Update(patch map[string]any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if len(patch) == 0 {
		return nil
	}
	if r.inAction {
		staged := make(map[string]any, len(patch))
		for k, v := range patch {
			if k == "" {
				return errors.New("empty model key")
			}
			cloned, err := cloneValue(v, 0)
			if err != nil {
				return err
			}
			staged[k] = cloned
		}
		for k, cloned := range staged {
			if cloned == nil {
				delete(r.Data, k)
			} else {
				r.Data[k] = cloned
			}
		}
		return nil
	}
	oldData := cloneData(r.Data)
	for k, v := range patch {
		if k == "" {
			r.Data = oldData
			return errors.New("empty model key")
		}
		cloned, err := cloneValue(v, 0)
		if err != nil {
			r.Data = oldData
			return err
		}
		if cloned == nil {
			delete(r.Data, k)
		} else {
			r.Data[k] = cloned
		}
	}
	if err := ValidateModel(r.Data); err != nil {
		r.Data = oldData
		return err
	}
	boundSnap := r.snapshotBoundStates()
	r.syncBoundWidgets()
	if r.ViewFunc != nil {
		if err := r.reconcileRoot(r.ViewFunc(r)); err != nil {
			r.Data = oldData
			r.restoreBoundStates(boundSnap)
			return err
		}
	} else {
		r.Revision++
		r.layoutValid = false
	}
	for k := range patch {
		oldVal := oldData[k]
		newVal := r.Data[k]
		if !equalDataVal(oldVal, newVal) {
			r.notifyState(k, oldVal, newVal)
		}
	}
	return nil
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
	if f, ok := floatVal(r.Data[key]); ok {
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
		if cloned, err := cloneValue(m, 0); err == nil {
			if cm, ok := cloned.(map[string]any); ok {
				return cm
			}
		}
	}
	return nil
}

func (r *Runtime) AddInt(key string, delta int) error {
	return r.Set(key, r.Int(key)+delta)
}

func (r *Runtime) ToggleBool(key string) error {
	return r.Set(key, !r.Bool(key))
}

func (r *Runtime) Toggle(key string) bool {
	current := r.Bool(key)
	next := !current
	if err := r.Set(key, next); err != nil {
		return current
	}
	return next
}

func (r *Runtime) Quit() error {
	return ErrQuit
}

func (r *Runtime) reloadGoRuntime(chunkName string) (*Runtime, error) {
	if chunkName == "" {
		chunkName = r.ChunkName
	}
	candidate := &Runtime{
		Nodes:             map[string]*Node{},
		State:             map[string]*WidgetState{},
		Data:              cloneData(r.Data),
		Theme:             r.Theme,
		Revision:          r.Revision,
		AnimationRevision: r.AnimationRevision,
		keymap:            maps.Clone(r.keymap),
		spatialNav:        r.spatialNav,
		Events:            cloneEvents(r.Events),
		modalID:           r.modalID,
		PreviousFocus:     r.PreviousFocus,
		ChunkName:         chunkName,
		Clipboard:         r.Clipboard,
		StateObservers:    append([]StateObserver(nil), r.StateObservers...),
		Inline:            r.Inline,
		InlineHeight:      r.InlineHeight,
		AltScreen:         r.AltScreen,
		GoActions:         cloneGoActions(r.GoActions),
		inlineActionKeys:  maps.Clone(r.inlineActionKeys),
		AllowHostActions:  r.AllowHostActions,
		ViewFunc:          r.ViewFunc,
	}
	nextRoot := r.Root
	if candidate.ViewFunc != nil {
		nextRoot = candidate.ViewFunc(candidate)
		if nextRoot == nil {
			return nil, errors.New("view function returned nil root")
		}
	}
	if err := candidate.reconcileWithPrevious(nextRoot, r); err != nil {
		return nil, err
	}
	return candidate, nil
}

func (r *Runtime) reload(source, chunkName string) (*Runtime, error) {
	if r.isClosed() {
		return nil, errors.New("runtime closed")
	}
	if chunkName == "" {
		chunkName = r.ChunkName
	}
	if source == "" && (r.ViewFunc != nil || (r.L == nil && r.Root != nil)) {
		return r.reloadGoRuntime(chunkName)
	}
	return loadRuntime(source, chunkName, r)
}

func (r *Runtime) Reload(source string) (*Runtime, error) {
	return r.reload(source, "")
}

func (r *Runtime) ReloadNamed(source, chunkName string) (*Runtime, error) {
	return r.reload(source, chunkName)
}

func (r *Runtime) Close() {
	r.closed = true
	if r.tasks != nil {
		r.tasks.Close()
		r.tasks = nil
	}
	if r.L != nil {
		r.L.Close()
		r.L = nil
	}
}

const maxHostEvents = 256

func (r *Runtime) DrainEvents() []HostEvent { events := r.Events; r.Events = nil; return events }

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
	cloned, err := cloneValue(payload, 0)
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
	r.Events = append(r.Events, HostEvent{Action: action, Payload: CopyValue(payload)})
}

func Demo() string { return assets.DemoSource }

func (r *Runtime) restore(old *Runtime) {
	for id, n := range r.Nodes {
		s := &WidgetState{Anchor: -1, Value: str(n, "text", ""), Selected: max(0, int(num(n, "selected", 0)))}
		if n.Type != "input" && n.Type != "textarea" {
			s.Value = ""
		}
		if old != nil && old.Nodes[id] != nil && old.Nodes[id].Type == n.Type && old.State[id] != nil {
			s = cloneWidgetState(old.State[id])
		}
		r.State[id] = s
		if b := str(n, "bind", ""); b != "" {
			if v, ok := r.Data[b].(string); ok {
				if v != s.Value {
					s.Value = v
					s.Cursor = max(0, min(s.Cursor, len(graphemes(v))))
					s.Anchor = -1
				}
			} else if _, exists := r.Data[b]; !exists {
				if old != nil && old.Nodes[id] != nil && str(old.Nodes[id], "bind", "") == b {
					s.Value = ""
					s.Cursor = 0
					s.Anchor = -1
				} else {
					r.Data[b] = s.Value
				}
			}
		}
	}
	r.Focus = ""
	for n := range visibleNodes(r.Root) {
		if !focusable(n) {
			continue
		}
		if r.Focus == "" {
			r.Focus = n.ID
		}
		if old != nil && n.ID == old.Focus {
			r.Focus = n.ID
			break
		}
	}
}

func (r *Runtime) inScope(n *Node) bool {
	if n == nil {
		return false
	}
	scope := r.scope()
	if scope == r.Root {
		return true
	}
	for node := range ordered(scope) {
		if node == n {
			return true
		}
	}
	return false
}

func (r *Runtime) SetFocus(id string) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if id == "" {
		r.Focus = ""
		return nil
	}
	n := r.Nodes[id]
	if n == nil || !focusable(n) {
		return fmt.Errorf("invalid focus: %s (expected visible, enabled focusable node)", id)
	}
	visible := false
	for node := range visibleNodes(r.Root) {
		if node == n {
			visible = true
			break
		}
	}
	if !visible {
		return fmt.Errorf("invalid focus: %s (hidden ancestor)", id)
	}
	if !r.inScope(n) {
		return fmt.Errorf("invalid focus: %s (outside active modal)", id)
	}
	r.Focus = id
	return nil
}

func (r *Runtime) FocusDirection(dir string) bool {
	return r.focusDirection(dir)
}

func (r *Runtime) FocusNext() string {
	next := r.nextFocusable(false)
	if next != "" {
		r.Focus = next
	}
	return next
}

func (r *Runtime) FocusPrev() string {
	prev := r.nextFocusable(true)
	if prev != "" {
		r.Focus = prev
	}
	return prev
}

func (r *Runtime) Patch(id string, props map[string]any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.ViewFunc != nil {
		return errors.New("Patch is not supported in reactive ViewFunc mode")
	}
	r.Staged = append(r.Staged, Operation{ID: id, Props: props})
	if r.inAction {
		return nil
	}
	return r.Commit()
}

func (r *Runtime) Replace(id string, subtree *Node) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.ViewFunc != nil {
		return errors.New("Replace is not supported in reactive ViewFunc mode")
	}
	r.Staged = append(r.Staged, Operation{ID: id, Tree: subtree, Replace: true})
	if r.inAction {
		return nil
	}
	return r.Commit()
}

func (r *Runtime) Commit() error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if len(r.Staged) == 0 && r.stagedFocus == nil {
		return nil
	}
	defer func() { r.Staged = nil; r.stagedFocus = nil }()
	root := r.Root
	if len(r.Staged) > 0 {
		root = cloneNode(r.Root)
	}
	origins := map[*Node]int{}
	properties := map[*Node]map[string]int{}
	operationError := func(err error) error {
		var detail *nodeError
		if errors.As(err, &detail) {
			nodeRef, _ := detail.NodeRef.(*Node)
			i := origins[nodeRef]
			if p := properties[nodeRef]; p != nil && p[detail.Property] != 0 {
				i = p[detail.Property]
			}
			if i == 0 && (nodeRef != nil || detail.NodeID != "") {
				targetID := detail.NodeID
				if nodeRef != nil {
					targetID = nodeRef.ID
				}
				for node, origin := range origins {
					if node.ID == targetID && origin > i {
						i = origin
					}
				}
			}
			if i != 0 {
				return fmt.Errorf("operations[%d]: %w", i, err)
			}
		}
		return err
	}
	for i, op := range r.Staged {
		n := findNode(root, op.ID)
		if n == nil {
			return fmt.Errorf("operations[%d]: unknown id %q", i+1, op.ID)
		}
		if op.Replace {
			if err := checkTreeShape(op.Tree); err != nil {
				return fmt.Errorf("operations[%d]: %w", i+1, err)
			}
			var replace func(**Node)
			replace = func(p **Node) {
				if (*p).ID == op.ID {
					clonedSub := cloneNode(op.Tree)
					if clonedSub.ID == "" {
						clonedSub.ID = op.ID
					}
					AutoAssignIDs(clonedSub)
					*p = clonedSub
					for added := range ordered(*p) {
						origins[added] = i + 1
					}
					return
				}
				for i := range (*p).Children {
					replace(&(*p).Children[i])
				}
			}
			replace(&root)
		} else {
			if properties[n] == nil {
				properties[n] = map[string]int{}
			}
			for k, v := range op.Props {
				n.Props[k] = v
				properties[n][k] = i + 1
			}
		}
	}
	candidate := *r
	candidate.GoActions = cloneGoActions(r.GoActions)
	if e := candidate.bindInlineActions(root); e != nil {
		return operationError(e)
	}
	ids, e := validateTree(root)
	if e != nil {
		return operationError(e)
	}
	if len(r.Staged) > 0 {
		for node := range ordered(root) {
			for key, value := range node.Props {
				cloned, err := cloneValue(value, 0)
				if err != nil {
					return operationError(&nodeError{NodeID: node.ID, NodeType: node.Type, NodeRef: node, Property: key, Err: err})
				}
				node.Props[key] = cloned
			}
		}
	}
	candidate.Root = root
	if e := candidate.validateActions(); e != nil {
		return operationError(e)
	}
	candidate.Nodes = ids
	candidate.State = map[string]*WidgetState{}
	candidate.Data = cloneData(r.Data)
	candidate.restore(r)
	if e := ValidateModel(candidate.Data); e != nil {
		return e
	}
	candidate.ReconcileFocus()
	if r.stagedFocus != nil {
		id := *r.stagedFocus
		n := candidate.Nodes[id]
		if n == nil || !focusable(n) {
			return fmt.Errorf("ui.focus: invalid focus: %s (expected visible, enabled focusable node)", id)
		}
		visible := false
		for node := range visibleNodes(candidate.Root) {
			if node == n {
				visible = true
				break
			}
		}
		if !visible {
			return fmt.Errorf("ui.focus: invalid focus: %s (hidden ancestor)", id)
		}
		candidate.Focus = id
		if candidate.modalID != "" {
			insideModal := false
			if modal := candidate.Nodes[candidate.modalID]; modal != nil {
				for node := range ordered(modal) {
					if node == n {
						insideModal = true
						break
					}
				}
			}
			if !insideModal {
				candidate.PreviousFocus = id
				candidate.ReconcileFocus()
			}
		}
	}
	if len(r.Staged) > 0 {
		candidate.layoutValid = false
	}
	candidate.Revision++
	*r = candidate
	return nil
}

func (r *Runtime) Action(name string, event map[string]any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inAction {
		return errors.New("nested action is not allowed")
	}
	if name == "" {
		return nil
	}
	if !r.hasAction(name) {
		return fmt.Errorf("unknown action %s", name)
	}
	oldSnap, err := snapshotLuaState(r.L, r.actions)
	if err != nil {
		return err
	}
	oldRoot := r.Root
	oldNodes := r.Nodes
	oldState := cloneStateMap(r.State)
	oldRevision := r.Revision
	oldLayoutValid := r.layoutValid
	oldAltScreen := r.AltScreen
	oldInline := r.Inline
	oldInlineHeight := r.InlineHeight
	oldGoActions := cloneGoActions(r.GoActions)
	oldInlineKeys := maps.Clone(r.inlineActionKeys)
	oldFocus := r.Focus
	oldPrevious := r.PreviousFocus
	oldModal := r.modalID
	oldData := r.Data
	r.Data = cloneData(oldData)
	oldEvents := cloneEvents(r.Events)
	r.Staged = nil
	r.stagedFocus = nil
	r.inAction = true
	committed := false
	defer func() {
		r.inAction = false
		if !committed {
			r.Root = oldRoot
			r.Nodes = oldNodes
			r.State = oldState
			r.Revision = oldRevision
			r.layoutValid = oldLayoutValid
			r.AltScreen = oldAltScreen
			r.Inline = oldInline
			r.InlineHeight = oldInlineHeight
			r.GoActions = oldGoActions
			r.inlineActionKeys = oldInlineKeys
			r.Data = oldData
			restoreLuaState(r.L, oldSnap)
			r.PreviousFocus = oldPrevious
			r.modalID = oldModal
			r.Staged = nil
			r.stagedFocus = nil
			r.Events = oldEvents
			r.Focus = oldFocus
		}
	}()
	ranAny := false
	if r.hasLuaAction(name) {
		f := r.actions.RawGetString(name).(*lua.LFunction)
		payload, err := toLua(r.L, event, "payload")
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		r.L.SetContext(ctx)
		defer r.L.RemoveContext()
		if e := r.L.CallByParam(lua.P{Fn: f, Protect: true}, payload); e != nil {
			return e
		}
		ranAny = true
	}
	quitRequested := false
	if !ranAny && r.hasGoAction(name) {
		if e := r.GoActions[name](r, event); e != nil {
			if errors.Is(e, ErrQuit) {
				quitRequested = true
			} else {
				return e
			}
		}
		ranAny = true
	}
	if !ranAny && r.AllowHostActions {
		if err := r.EnqueueEvent(name, event); err != nil {
			return err
		}
	}
	if e := ValidateModel(r.Data); e != nil {
		return e
	}
	if e := r.Commit(); e != nil {
		return e
	}
	if r.ViewFunc != nil {
		if e := r.reconcileRoot(r.ViewFunc(r)); e != nil {
			return e
		}
	}
	r.syncBoundWidgets()
	r.Revision = oldRevision + 1
	r.layoutValid = false
	committed = true
	r.inAction = false
	if len(r.StateObservers) > 0 {
		for k, v := range r.Data {
			if oldVal, exists := oldData[k]; !exists || !equalDataVal(oldVal, v) {
				r.notifyState(k, oldVal, v)
			}
		}
		for k, oldVal := range oldData {
			if _, exists := r.Data[k]; !exists {
				r.notifyState(k, oldVal, nil)
			}
		}
	}
	if quitRequested {
		return ErrQuit
	}
	return nil
}

func equalDataVal(a, b any) bool { return state.EqualValue(a, b) }

func cloneEvents(events []HostEvent) []HostEvent {
	if len(events) == 0 {
		return nil
	}
	out := make([]HostEvent, len(events))
	for i, ev := range events {
		cloned, err := cloneValue(ev.Payload, 0)
		if err != nil {
			cloned = ev.Payload
		}
		out[i] = HostEvent{Action: ev.Action, Payload: cloned}
	}
	return out
}

func cloneData(src map[string]any) map[string]any { return state.CloneData(src) }

func cloneStateMap(src map[string]*WidgetState) map[string]*WidgetState {
	return state.CloneStateMap(src)
}

const maxLuaSnapshotEntries = 262144

type luaStateSnapshot struct {
	globals  map[lua.LValue]lua.LValue
	upvalues map[*lua.Upvalue]lua.LValue
}

func snapshotLuaState(L *lua.LState, actions *lua.LTable) (luaStateSnapshot, error) {
	if L == nil || L.G == nil || L.G.Global == nil {
		return luaStateSnapshot{}, nil
	}
	cloned := make(map[*lua.LTable]*lua.LTable)
	var pending []*lua.LTable
	entries := 0
	snap := luaStateSnapshot{
		globals:  make(map[lua.LValue]lua.LValue),
		upvalues: make(map[*lua.Upvalue]lua.LValue),
	}
	var cloneErr error
	cloneVal := func(v lua.LValue) lua.LValue {
		if cloneErr != nil {
			return v
		}
		t, ok := v.(*lua.LTable)
		if !ok || t == nil || t == L.G.Global {
			return v
		}
		if existing, ok := cloned[t]; ok {
			return existing
		}
		entries++
		if entries > maxLuaSnapshotEntries {
			cloneErr = errors.New("lua state exceeds snapshot limit")
			return v
		}
		copyTbl := L.NewTable()
		cloned[t] = copyTbl
		pending = append(pending, t)
		return copyTbl
	}
	drainPending := func() error {
		for len(pending) > 0 {
			if cloneErr != nil {
				return cloneErr
			}
			src := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			dst := cloned[src]
			if src.Metatable != nil && src.Metatable != lua.LNil {
				dst.Metatable = cloneVal(src.Metatable)
				if cloneErr != nil {
					return cloneErr
				}
			}
			src.ForEach(func(k, val lua.LValue) {
				if cloneErr != nil {
					return
				}
				entries++
				if entries > maxLuaSnapshotEntries {
					cloneErr = errors.New("lua state exceeds snapshot limit")
					return
				}
				ck := cloneVal(k)
				cv := cloneVal(val)
				if cloneErr != nil {
					return
				}
				dst.RawSet(ck, cv)
			})
		}
		return cloneErr
	}
	L.G.Global.ForEach(func(k, v lua.LValue) {
		if cloneErr != nil {
			return
		}
		ck := cloneVal(k)
		cv := cloneVal(v)
		if cloneErr == nil {
			snap.globals[ck] = cv
		}
	})
	if err := drainPending(); err != nil {
		return luaStateSnapshot{}, err
	}
	visitedTables := make(map[*lua.LTable]struct{})
	visitedFuncs := make(map[*lua.LFunction]struct{})
	var queue []lua.LValue
	enqueue := func(v lua.LValue) {
		if v != nil && v != lua.LNil {
			queue = append(queue, v)
		}
	}
	if actions != nil {
		enqueue(actions)
	}
	enqueue(L.G.Global)
	for len(queue) > 0 {
		v := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		switch x := v.(type) {
		case *lua.LFunction:
			if x == nil || x.IsG {
				continue
			}
			if _, ok := visitedFuncs[x]; ok {
				continue
			}
			visitedFuncs[x] = struct{}{}
			for _, uv := range x.Upvalues {
				if uv == nil {
					continue
				}
				if _, ok := snap.upvalues[uv]; ok {
					continue
				}
				val := uv.Value()
				snap.upvalues[uv] = cloneVal(val)
				if err := drainPending(); err != nil {
					return luaStateSnapshot{}, err
				}
				enqueue(val)
			}
		case *lua.LTable:
			if x == nil {
				continue
			}
			if _, ok := visitedTables[x]; ok {
				continue
			}
			visitedTables[x] = struct{}{}
			if x.Metatable != nil && x.Metatable != lua.LNil {
				enqueue(x.Metatable)
			}
			x.ForEach(func(k, val lua.LValue) {
				enqueue(k)
				enqueue(val)
			})
		}
	}
	return snap, nil
}

func restoreLuaState(L *lua.LState, snap luaStateSnapshot) {
	if L == nil || L.G == nil || L.G.Global == nil {
		return
	}
	if snap.globals != nil {
		var toDelete []lua.LValue
		L.G.Global.ForEach(func(k, _ lua.LValue) {
			if _, ok := snap.globals[k]; !ok {
				toDelete = append(toDelete, k)
			}
		})
		for _, k := range toDelete {
			L.G.Global.RawSet(k, lua.LNil)
		}
		for k, v := range snap.globals {
			L.G.Global.RawSet(k, v)
		}
	}
	for uv, val := range snap.upvalues {
		uv.SetValue(val)
	}
}
