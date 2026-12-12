package runtime

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/assets"
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/input"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func Demo() string { return assets.DemoSource }

func Load(source string) (*Runtime, error) { return loadRuntime(source, "", nil) }

func LoadNamed(source, chunkName string) (*Runtime, error) {
	return loadRuntime(source, chunkName, nil)
}

func LoadWithConfig(source, chunkName string, initialData map[string]any, goActions map[string]func(*Runtime, map[string]any) error, allowHostActions bool, viewport ...Viewport) (*Runtime, error) {
	return LoadWithSlots(source, chunkName, initialData, goActions, allowHostActions, nil, viewport...)
}

func LoadWithSlots(source, chunkName string, initialData map[string]any, goActions map[string]func(*Runtime, map[string]any) error, allowHostActions bool, slots map[string]func(*Runtime) *widgets.Node, viewport ...Viewport) (*Runtime, error) {
	return LoadWithModules(source, chunkName, initialData, goActions, allowHostActions, slots, nil, viewport...)
}

func LoadWithModules(source, chunkName string, initialData map[string]any, goActions map[string]func(*Runtime, map[string]any) error, allowHostActions bool, slots map[string]func(*Runtime) *widgets.Node, readModule scriptlua.ModuleReader, viewport ...Viewport) (*Runtime, error) {
	for name, build := range slots {
		if _, err := core.SlotID(name); err != nil {
			return nil, fmt.Errorf("WithSlot(%q): %w", name, err)
		}
		if build == nil {
			return nil, fmt.Errorf("WithSlot(%q): nil builder", name)
		}
	}
	if len(slots) != 0 {
		for name := range goActions {
			if strings.HasPrefix(name, inlineActionPrefix) {
				return nil, fmt.Errorf("Go action %q uses the reserved inline prefix", name)
			}
		}
	}
	var seed *Runtime
	if len(initialData) > 0 || len(goActions) > 0 || allowHostActions || len(slots) > 0 {
		seed = &Runtime{
			Data:             state.CloneData(initialData),
			ChunkName:        chunkName,
			AltScreen:        true,
			GoActions:        cloneGoActions(goActions),
			AllowHostActions: allowHostActions,
			slotBuilders:     maps.Clone(slots),
		}
	}
	return loadRuntimeWithModules(source, chunkName, seed, readModule, viewport...)
}

func LoadNode(root *widgets.Node, data map[string]any, goActions map[string]func(*Runtime, map[string]any) error, allowHostActions bool, viewport ...Viewport) (*Runtime, error) {
	if root == nil {
		return nil, errors.New("view root is nil")
	}
	if err := widgets.CheckTreeShape(root); err != nil {
		return nil, err
	}
	clonedRoot := widgets.CloneNode(root)
	widgets.AutoAssignIDs(clonedRoot)
	r := &Runtime{
		Root:             clonedRoot,
		State:            map[string]*state.WidgetState{},
		Data:             state.CloneData(data),
		ChunkName:        "<go>",
		AltScreen:        true,
		GoActions:        cloneGoActions(goActions),
		AllowHostActions: allowHostActions,
	}
	r.configureViewport(viewport)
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
	if err := r.restore(nil); err != nil {
		return nil, err
	}
	if err := core.ValidateModel(r.Data); err != nil {
		return nil, err
	}
	if r.focusLifecycle.hasAuto || r.focusLifecycle.hasEvents {
		r.reconcileTreeFocus(nil)
	}
	return r, nil
}

func LoadViewFunc(viewFn func(*Runtime) *widgets.Node, data map[string]any, goActions map[string]func(*Runtime, map[string]any) error, allowHostActions bool, viewport ...Viewport) (*Runtime, error) {
	if viewFn == nil {
		return nil, errors.New("view function is nil")
	}
	r := &Runtime{
		Nodes:            map[string]*widgets.Node{},
		State:            map[string]*state.WidgetState{},
		Data:             state.CloneData(data),
		ChunkName:        "<go-view>",
		AltScreen:        true,
		GoActions:        cloneGoActions(goActions),
		AllowHostActions: allowHostActions,
		ViewFunc:         viewFn,
	}
	r.configureViewport(viewport)
	if err := r.commitView(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Runtime) luaHost() scriptlua.Host {
	return scriptlua.Host{
		ViewportSize: r.ViewportSize,
		PendingChord: r.PendingChord,
		ReadOnly:     func() bool { return r.inRender },
		Styles:       func() map[string]core.Style { return r.luaStyles },
		StagedCount:  func() int { return len(r.Staged) },
		StagePatch: func(id string, props map[string]any, source core.SourceLocation) error {
			if r.luaRender != nil {
				return errors.New("patch is unavailable in reactive render mode")
			}
			if err := scriptlua.ResolveStyleName(props, r.luaStyles); err != nil {
				return fmt.Errorf("patch %q: %w", id, err)
			}
			r.Staged = append(r.Staged, widgets.Operation{ID: id, Props: props, Source: source})
			if len(r.Staged) > core.MaxNodes {
				return errors.New("too many operations")
			}
			return nil
		},
		StageReplace: func(id string, tree *widgets.Node, source core.SourceLocation) error {
			if r.luaRender != nil {
				return errors.New("replace is unavailable in reactive render mode")
			}
			r.Staged = append(r.Staged, widgets.Operation{ID: id, Tree: tree, Replace: true, Source: source})
			if len(r.Staged) > core.MaxNodes {
				return errors.New("too many operations")
			}
			return nil
		},
		ScrollTo: func(id string, offset ...int) error {
			if !r.inAction {
				return errors.New("scroll mutation requires an action")
			}
			return r.ScrollTo(id, offset...)
		},
		ScrollToBottom: func(id string) error {
			if !r.inAction {
				return errors.New("scroll mutation requires an action")
			}
			return r.ScrollToBottom(id)
		},
		ScrollToIndex: func(id string, index int) error {
			if !r.inAction {
				return errors.New("scroll mutation requires an action")
			}
			return r.ScrollToIndex(id, index)
		},
		IsAtBottom:  r.luaIsAtBottom,
		EditorSpans: r.EditorSpans,
		BeginFormValidation: func(id string) (string, error) {
			if !r.inAction {
				return "", errors.New("form validation requires an action")
			}
			return r.BeginFormValidation(id)
		},
		ApplyFormValidation: func(id, ticket string, messages map[string]string) (bool, error) {
			if !r.inAction {
				return false, errors.New("form validation requires an action")
			}
			return r.ApplyFormValidation(id, ticket, messages)
		},
		SetFocus: func(id string) { r.stagedFocus = &focusIntent{id: id, strict: true} },
		Focused: func() string {
			if r.stagedFocus != nil {
				return r.stagedFocus.id
			}
			return r.Focus
		},
		FocusDirection: func(dir string) string {
			nr := r.navRuntime()
			nr.ReconcileFocus()
			curr := nr.Nodes[nr.Focus]
			if r.stagedFocus != nil {
				curr = nr.Nodes[r.stagedFocus.id]
			}
			if curr == nil {
				return ""
			}
			target := input.FindDirectionNode(nr.Root, curr, dir)
			if target != nil {
				r.stagedFocus = &focusIntent{id: target.ID, strict: true}
				return target.ID
			}
			return ""
		},
		FocusNext: func() string {
			nr := r.navRuntime()
			target := nr.nextFocusable(false)
			if target != "" {
				r.stagedFocus = &focusIntent{id: target, strict: true}
			}
			return target
		},
		FocusPrev: func() string {
			nr := r.navRuntime()
			target := nr.nextFocusable(true)
			if target != "" {
				r.stagedFocus = &focusIntent{id: target, strict: true}
			}
			return target
		},
		Dispatch: func(action string, payload any, replace bool) error {
			if replace {
				for i := len(r.Events) - 1; i >= 0; i-- {
					if r.Events[i].Action == action {
						r.Events[i].Payload = payload
						return nil
					}
				}
			}
			if len(r.Events) >= maxHostEvents {
				return errors.New("host event queue full")
			}
			r.appendHostEvent(action, payload)
			return nil
		},
		GetData: func(key string) any { return r.Data[key] },
		SetData: r.setModelValue,
		ClipboardGet: func() (string, error) {
			if !r.inAction {
				return "", nil
			}
			if r.stagedClipboard != nil {
				return *r.stagedClipboard, nil
			}
			return r.ClipboardAdapter().Read()
		},
		ClipboardSet: func(text string) error {
			if !r.inAction {
				return errors.New("clipboard writes are forbidden during initialization")
			}
			if len(text) > core.MaxText {
				return errors.New("clipboard text exceeds 1 MiB")
			}
			r.stagedClipboard = &text
			return nil
		},
		EnterAltScreen: func() {
			if !r.inAction {
				return
			}
			r.AltScreen = true
			r.Inline = false
			if len(r.Events) < maxHostEvents {
				r.appendHostEvent("__alt_screen", true)
			}
		},
		ExitAltScreen: func() {
			if !r.inAction {
				return
			}
			r.AltScreen = false
			r.Inline = true
			if len(r.Events) < maxHostEvents {
				r.appendHostEvent("__alt_screen", false)
			}
		},
	}
}

func loadRuntime(source, chunkName string, old *Runtime, viewport ...Viewport) (*Runtime, error) {
	return loadRuntimeWithModules(source, chunkName, old, nil, viewport...)
}

func loadRuntimeWithModules(source, chunkName string, old *Runtime, readModule scriptlua.ModuleReader, viewport ...Viewport) (*Runtime, error) {
	if chunkName == "" {
		if old != nil && old.ChunkName != "" {
			chunkName = old.ChunkName
		} else {
			chunkName = "<string>"
		}
	}
	r := &Runtime{
		Nodes:     map[string]*widgets.Node{},
		State:     map[string]*state.WidgetState{},
		Data:      map[string]any{},
		ChunkName: chunkName,
		AltScreen: true,
	}
	if old != nil {
		r.Data = state.CloneData(old.Data)
		r.Revision = old.Revision + 1
		r.modelRev = old.modelRev
		r.structureRev = old.structureRev + 1
		r.generation = old.generation + 1
		r.baseTheme = old.baseTheme
		if old.declaredTheme == (core.Theme{}) {
			r.baseTheme = old.Theme
		}
		r.themeRev = old.themeRev
		r.Inline = old.Inline
		r.InlineHeight = old.InlineHeight
		r.screenSize = old.screenSize
		r.AltScreen = old.AltScreen
		r.windowUnfocused = old.windowUnfocused
		r.mouseOverride = cloneBoolPtr(old.mouseOverride)
		r.title = old.title
		r.copyOnSelect = old.copyOnSelect
		r.GoActions = cloneGoActions(old.GoActions)
		for k := range old.inlineActionKeys {
			delete(r.GoActions, k)
		}
		r.AllowHostActions = old.AllowHostActions
		r.ViewFunc = old.ViewFunc
		r.slotBuilders = old.slotBuilders
	}
	r.configureViewport(viewport)
	loaded, err := scriptlua.LoadScript(source, chunkName, r.luaHost(), readModule)
	if err != nil {
		return nil, err
	}
	r.L = loaded.L
	success := false
	defer func() {
		if !success {
			r.Close()
		}
	}()
	r.actions = loaded.Actions
	r.luaStyles = loaded.Styles
	r.luaWatch = loaded.Watch
	r.luaRender = loaded.Render
	r.declaredTheme = loaded.Theme
	r.SetBaseTheme(r.baseTheme)
	r.keymap = loaded.Keymap
	if old != nil {
		r.clock = old.clock
		r.leaderKey = old.leaderKey
		r.chordTimeout = old.chordTimeout
		r.keyBindings = old.keyBindings.Clone()
		r.chord.Clock = old.clock
		r.chord.Leader = old.leaderKey
		r.chord.Timeout = old.chordTimeout
	}
	r.recompileKeymap()
	if old != nil {
		r.modalID = old.modalID
		r.PreviousFocus = old.PreviousFocus
		r.focusStack = slices.Clone(old.focusStack)
		r.focusEpoch = old.focusEpoch
		r.focusLifecycle.observed = old.focusLifecycle.observed
		r.focusLifecycle.mountEpoch = old.focusLifecycle.mountEpoch
		r.spatialNav = old.spatialNav
	}
	if loaded.SpatialNav != nil {
		r.spatialNav = *loaded.SpatialNav
	}
	if len(r.Staged) > 0 || r.stagedFocus != nil {
		return nil, errors.New("UI mutation during initialization forbidden")
	}
	r.Events = nil
	if r.luaRender != nil {
		if err := core.ValidateModel(r.Data); err != nil {
			return nil, err
		}
		if err := r.commitViewWithBudget(old, scriptlua.LoadBudget); err != nil {
			return nil, err
		}
	} else if err := r.mountLuaView(loaded, old); err != nil {
		return nil, err
	}
	if r.luaRender == nil && (r.focusLifecycle.hasAuto || r.focusLifecycle.hasEvents || len(r.slotBuilders) != 0) {
		r.reconcileTreeFocus(old)
	}
	if r.privateSlotAction(r.focusLifecycle.unmounted.action) {
		r.focusLifecycle.unmounted = focusBlur{}
		r.focusLifecycle.observed = focusTracker{}
	}
	if old != nil {
		r.Clipboard = old.Clipboard
		r.StateObservers = old.StateObservers
		r.RequestPasteFn = old.RequestPasteFn
		r.RequestExecFn = old.RequestExecFn
		r.RequestSuspendFn = old.RequestSuspendFn
		r.CommandGuard = old.CommandGuard
		r.Events = append([]HostEvent(nil), old.Events...)
	}
	success = true
	return r, nil
}

func (r *Runtime) mountLuaView(loaded *scriptlua.LoadedScript, old *Runtime) error {
	if loaded.HasSlots {
		if err := r.resolveSlots(loaded.Root, false); err != nil {
			return err
		}
		if err := r.bindInlineActions(loaded.Root); err != nil {
			return err
		}
		if err := sanitizeGoTreeProps(loaded.Root); err != nil {
			return err
		}
	}
	r.Root = loaded.Root
	var err error
	if r.Nodes, err = validateTree(r.Root); err != nil {
		return err
	}
	if err := r.validateActions(); err != nil {
		return err
	}
	if err := r.restore(old); err != nil {
		return err
	}
	return core.ValidateModel(r.Data)
}

func (r *Runtime) Close() {
	r.closed = true
	r.memo = memoCache{}
	r.measureCache = nil
	r.devTools = nil
	r.RequestPasteFn = nil
	r.RequestExecFn = nil
	r.RequestSuspendFn = nil
	r.chord.Reset()
	if r.tasks != nil {
		r.tasks.Close()
		r.tasks = nil
	}
	hadLua := r.L != nil
	if hadLua {
		r.L.Close()
		r.L = nil
	}
	if hadLua || len(r.slotBuilders) != 0 {
		r.slotBuilders = nil
		r.actions = nil
		r.luaStyles = nil
		r.luaWatch = scriptlua.Watchers{}
		r.luaRender = nil
		r.GoActions = nil
		r.inlineActionKeys = nil
		r.Root, r.Nodes, r.State = nil, nil, nil
		r.treeIndex, r.overlayIndex = nil, nil
		r.focusLifecycle = focusLifecycle{}
		r.Staged = nil
	}
}

func (r *Runtime) inputState() *input.State {
	r.chord.Clock = r.clock
	r.chord.Leader = r.leaderKey
	r.chord.Timeout = r.chordTimeout
	var sf *string
	if r.stagedFocus != nil {
		id := r.stagedFocus.id
		sf = &id
	}
	return &input.State{
		ModalID:         r.modalID,
		PreviousFocus:   r.PreviousFocus,
		FocusStack:      r.focusStack,
		FocusEpoch:      r.focusEpoch,
		StagedFocus:     sf,
		DragID:          r.dragID,
		Selecting:       r.selecting,
		HoveredID:       r.hoveredID,
		MouseDown:       r.mouseDown,
		DownButton:      r.downButton,
		LastClickX:      r.lastClickX,
		LastClickY:      r.lastClickY,
		LastClickButton: r.lastClickButton,
		LastClickTime:   r.lastClickTime,
		ClickCount:      r.clickCount,
		BackdropPress:   r.backdropPress,
		Chord:           &r.chord,
	}
}

func (r *Runtime) syncInputState(st *input.State) {
	if st == nil {
		return
	}
	r.modalID = st.ModalID
	r.PreviousFocus = st.PreviousFocus
	r.focusStack = st.FocusStack
	r.focusEpoch = st.FocusEpoch
	r.dragID = st.DragID
	r.selecting = st.Selecting
	r.hoveredID = st.HoveredID
	r.mouseDown = st.MouseDown
	r.downButton = st.DownButton
	r.lastClickX = st.LastClickX
	r.lastClickY = st.LastClickY
	r.lastClickButton = st.LastClickButton
	r.lastClickTime = st.LastClickTime
	r.clickCount = st.ClickCount
	r.backdropPress = st.BackdropPress
}

func (r *Runtime) navRuntime() *Runtime {
	if len(r.Staged) == 0 || r.Root == nil {
		return &Runtime{
			Root:            r.Root,
			Nodes:           r.Nodes,
			Focus:           r.Focus,
			PreviousFocus:   r.PreviousFocus,
			modalID:         r.modalID,
			focusStack:      slices.Clone(r.focusStack),
			focusEpoch:      r.focusEpoch,
			stagedFocus:     r.stagedFocus,
			State:           r.State,
			Data:            r.Data,
			hoveredID:       r.hoveredID,
			selecting:       r.selecting,
			selection:       r.selection,
			selectionSource: r.selectionSource,
			chord:           r.chord.Clone(),
		}
	}
	root := widgets.CloneNode(r.Root)
	for _, op := range r.Staged {
		if op.Err != nil {
			continue
		}
		target := widgets.FindNode(root, op.ID)
		if target == nil {
			continue
		}
		if op.Replace {
			if widgets.CheckTreeShape(op.Tree) != nil {
				continue
			}
			var replace func(**widgets.Node)
			replace = func(p **widgets.Node) {
				if (*p).ID == op.ID {
					*p = widgets.CloneNode(op.Tree)
					return
				}
				for i := range (*p).Children {
					replace(&(*p).Children[i])
				}
			}
			replace(&root)
		} else {
			for k, v := range op.Props {
				if v == nil {
					delete(target.Props, k)
				} else {
					target.Props[k] = v
				}
			}
		}
	}
	ids := map[string]*widgets.Node{}
	var indexNodes func(*widgets.Node)
	indexNodes = func(n *widgets.Node) {
		if n == nil {
			return
		}
		if n.ID != "" {
			ids[n.ID] = n
		}
		for _, ch := range n.Children {
			indexNodes(ch)
		}
	}
	indexNodes(root)
	if r.Root.Clip.W > 0 || r.Root.Clip.H > 0 {
		layout.Layout(root, r.Root.Rect.W, r.Root.Rect.H)
	}
	return &Runtime{
		Root:          root,
		Nodes:         ids,
		Focus:         r.Focus,
		PreviousFocus: r.PreviousFocus,
		stagedFocus:   r.stagedFocus,
		State:         r.State,
		Data:          r.Data,
	}
}

func (r *Runtime) nextFocusable(back bool) string {
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	id := input.NextFocusable(ctx, st, back)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	return id
}

func (r *Runtime) focusDirection(dir string) bool {
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	ok := input.FocusDirection(ctx, st, dir)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	return ok
}

func (r *Runtime) ReconcileFocus() {
	st := r.inputState()
	ctx := r.visualContext()
	input.ReconcileFocus(&ctx, st)
	r.Focus = ctx.Focus
	r.hoveredID = st.HoveredID
	if ctx.LayoutDirty {
		r.layoutValid = false
	}
	r.syncTextSelection(&ctx)
	r.syncInputState(st)
	r.syncCloseLatch()
}

func isNodeVisible(root, target *widgets.Node) bool {
	if root == nil || target == nil {
		return false
	}
	for node := range widgets.VisibleNodes(root) {
		if node == target {
			return true
		}
	}
	return false
}

func (r *Runtime) SetFocus(id string) error {
	return r.focusEvent(func() error { return r.setFocus(id) })
}

func (r *Runtime) setFocus(id string) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if r.inAction {
		if id == "" {
			r.Focus = ""
			r.stagedFocus = &focusIntent{id: "", strict: false}
			return nil
		}
		r.stagedFocus = &focusIntent{id: id, strict: false}
		if n := r.Nodes[id]; n != nil && widgets.Focusable(n) && isNodeVisible(r.Root, n) && r.OverlayIndex().InScope(n) {
			r.Focus = id
		}
		return nil
	}
	if id == "" {
		r.Focus = ""
		return nil
	}
	r.refreshAnchors()
	n := r.Nodes[id]
	if n == nil || !widgets.Focusable(n) {
		return fmt.Errorf("invalid focus: %s (expected visible, enabled focusable node)", id)
	}
	if !isNodeVisible(r.Root, n) {
		return fmt.Errorf("invalid focus: %s (hidden ancestor)", id)
	}
	if !r.OverlayIndex().InScope(n) {
		return fmt.Errorf("invalid focus: %s (outside active modal)", id)
	}
	r.Focus = id
	r.syncFocusStackEntry(r.modalID, id)
	return nil
}

func (r *Runtime) syncFocusStackEntry(scopeID, focusID string) {
	if len(r.focusStack) == 0 {
		r.ReconcileFocus()
	}
	for i := len(r.focusStack) - 1; i >= 0; i-- {
		if r.focusStack[i].ScopeID != scopeID {
			continue
		}
		scopeNode := r.Root
		if scopeID != "" {
			scopeNode = r.Nodes[scopeID]
		}
		focusables := input.ScopeFocusables(r.Root, scopeNode)
		idx := 0
		for j, fn := range focusables {
			if fn.ID == focusID {
				idx = j
				break
			}
		}
		r.focusStack[i].LastFocus = focusID
		r.focusStack[i].LastIndex = idx
		if i < len(r.focusStack)-1 && i == len(r.focusStack)-2 {
			r.PreviousFocus = focusID
		}
		return
	}
}

func (r *Runtime) FocusDirection(dir string) bool {
	if r.inRender {
		return false
	}
	ok := r.focusDirection(dir)
	if ok && r.Focus != "" {
		r.syncFocusStackEntry(r.modalID, r.Focus)
	}
	return ok
}

func (r *Runtime) FocusNext() string {
	if r.inRender {
		return ""
	}
	next := r.nextFocusable(false)
	if next != "" {
		r.Focus = next
		r.syncFocusStackEntry(r.modalID, next)
	}
	return next
}

func (r *Runtime) FocusPrev() string {
	if r.inRender {
		return ""
	}
	prev := r.nextFocusable(true)
	if prev != "" {
		r.Focus = prev
		r.syncFocusStackEntry(r.modalID, prev)
	}
	return prev
}

func (r *Runtime) Key(e *tcell.EventKey) error {
	if r.DevToolsOpen() && !r.inAction && !r.inRender {
		r.devTools.key(e)
		return nil
	}
	return r.focusEvent(func() error { return r.key(e) })
}

func (r *Runtime) key(e *tcell.EventKey) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if !r.inAction {
		r.refreshAnchors()
	}
	if r.hasTooltips && e != nil && e.Key() == tcell.KeyEscape {
		r.dismissTooltips()
	}
	r.refreshInputLayout()
	r.refreshVirtualInput()
	r.ClipboardAdapter()
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	km := r.effectiveKeymap
	if km == nil {
		km = r.keymap
	}
	opts := input.Options{
		Focus:          st,
		Keymap:         km,
		CompiledKeymap: r.compiledKeymap,
		Chord:          &r.chord,
		SpatialNav:     r.spatialNav,
		CloseModal: func(id string) error {
			r.syncWidgetContext(ctx)
			r.syncInputState(st)
			err := r.requestModalClose(id, "esc")
			r.refreshWidgetContext(ctx)
			*st = *r.inputState()
			return err
		},
	}
	if r.devTools != nil && r.devTools.toggle.Matches(e) && (r.downButton == "" || r.downButton == core.MouseNone) && !r.inAction {
		opts.OnUnbound = r.devTools.show
	}
	err := input.HandleKey(ctx, opts, e)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	if r.hasTooltips {
		r.updateTooltips(r.Now(), false)
	}
	if r.hasCursorAnchors {
		r.layoutValid = false
	}
	return err
}

func (r *Runtime) Mouse(e *tcell.EventMouse) error {
	return r.focusEvent(func() error { return r.mouse(e) })
}

func (r *Runtime) mouse(e *tcell.EventMouse) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if !r.inAction {
		r.refreshAnchors()
	}
	r.refreshInputLayout()
	r.refreshVirtualInput()
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	ctx.BackdropClick = func(id string) error {
		r.syncWidgetContext(ctx)
		r.syncInputState(st)
		err := r.requestModalClose(id, "backdrop")
		r.refreshWidgetContext(ctx)
		*st = *r.inputState()
		return err
	}
	err := input.HandleMouse(ctx, st, e)
	if ctx.Selection.Active && !ctx.SelectionSource.Captured() {
		ctx.CaptureTextSelection(ctx.Nodes[ctx.Selection.NodeID])
	}
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	if r.hasTooltips {
		r.updateTooltips(r.Now(), false)
	}
	if r.hasCursorAnchors {
		r.layoutValid = false
	}
	return err
}

func (r *Runtime) Paste(raw string) error {
	return r.focusEvent(func() error { return r.paste(raw) })
}

func (r *Runtime) paste(raw string) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if !r.inAction {
		r.refreshAnchors()
	}
	st := r.inputState()
	ctx := r.widgetContextWithFocus(st)
	err := input.Paste(ctx, st, raw)
	r.syncWidgetContext(ctx)
	r.syncInputState(st)
	if r.hasCursorAnchors {
		r.layoutValid = false
	}
	return err
}
