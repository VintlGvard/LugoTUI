package runtime

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
)

func validateTree(root *widgets.Node) (map[string]*widgets.Node, error) {
	nodes, err := widgets.ValidateTree(root, collections.Validate, primitives.Validate, editors.Validate)
	if err != nil {
		return nil, err
	}
	if _, err := widgets.AnchorLinks(root); err != nil {
		widgets.SetErrorNodePath(root, err)
		return nil, err
	}
	return nodes, nil
}

func sanitizeGoTreeProps(root *widgets.Node) error {
	for node := range widgets.Ordered(root) {
		if err := sanitizeGoNodeProps(node); err != nil {
			widgets.SetErrorNodePath(root, err)
			return err
		}
	}
	return nil
}

func sanitizeGoNodeProps(node *widgets.Node) error {
	for key, value := range node.Props {
		cloned, err := core.CloneValue(value)
		if err != nil {
			return &core.NodeError{NodeID: node.ID, NodeType: node.Type, NodeRef: node, Property: key, Err: err}
		}
		node.Props[key] = cloned
	}
	return nil
}

func wrapInlineAction(raw any) (GoActionFunc, bool) {
	switch fn := raw.(type) {
	case GoActionFunc:
		if fn == nil {
			return nil, true
		}
		return fn, true
	case func() error:
		if fn == nil {
			return nil, true
		}
		return func(_ *Runtime, _ map[string]any) error { return fn() }, true
	case func():
		if fn == nil {
			return nil, true
		}
		return func(_ *Runtime, _ map[string]any) error { fn(); return nil }, true
	case func(map[string]any) error:
		if fn == nil {
			return nil, true
		}
		return func(_ *Runtime, payload map[string]any) error { return fn(payload) }, true
	case func(any) error:
		if fn == nil {
			return nil, true
		}
		return func(_ *Runtime, payload map[string]any) error { return fn(payload) }, true
	case func(string):
		if fn == nil {
			return nil, true
		}
		return func(_ *Runtime, payload map[string]any) error {
			fn(core.ExtractPayloadText(payload))
			return nil
		}, true
	case func(string) error:
		if fn == nil {
			return nil, true
		}
		return func(_ *Runtime, payload map[string]any) error { return fn(core.ExtractPayloadText(payload)) }, true
	default:
		return nil, false
	}
}

func (r *Runtime) bindInlineActions(root *widgets.Node) error {
	r.resetInlineActions()
	for node := range widgets.Ordered(root) {
		if err := bindNodeInline(node, r.registerInlineAction); err != nil {
			widgets.SetErrorNodePath(root, err)
			return err
		}
	}
	return nil
}

func (r *Runtime) resetInlineActions() {
	if r.GoActions == nil {
		r.GoActions = map[string]GoActionFunc{}
	}
	for k := range r.inlineActionKeys {
		delete(r.GoActions, k)
	}
	r.inlineActionKeys = make(map[string]struct{})
	r.inlineActionsDirty = false
}

func (r *Runtime) registerInlineAction(name string, fn GoActionFunc) {
	r.GoActions[name] = fn
	r.inlineActionKeys[name] = struct{}{}
}

func bindNodeInline(n *widgets.Node, register func(string, GoActionFunc)) error {
	if len(n.InlineActions) == 0 {
		return nil
	}
	if n.Props == nil {
		n.Props = make(map[string]any)
	}
	var keymap map[string]any
	for prop, raw := range n.InlineActions {
		if raw == nil {
			continue
		}
		if prop == widgets.SelectPopupKey && widgets.IsSelectPopup(n) {
			continue
		}
		if prop == widgets.RenderItemKey {
			if n.Type != "virtual_list" || !validItemRenderer(raw) {
				return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: prop, Err: errors.New("render_item requires a virtual list renderer")}
			}
			continue
		}
		fn, supported := wrapInlineAction(raw)
		if !supported {
			return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: prop, Err: fmt.Errorf("unsupported inline action type %T", raw)}
		}
		if fn == nil {
			continue
		}
		prefix := inlineActionPrefix + n.ID + ":"
		action := prefix + prop
		if key, isKey := strings.CutPrefix(prop, "keymap:"); isKey {
			action = prefix + "key:" + key
			if keymap == nil {
				old, _ := n.Props["keymap"].(map[string]any)
				keymap = maps.Clone(old)
				if keymap == nil {
					keymap = make(map[string]any)
				}
				n.Props["keymap"] = keymap
			}
			keymap[key] = action
		} else {
			n.Props[prop] = action
		}
		if register != nil {
			register(action, fn)
		}
	}
	return nil
}

func (r *Runtime) inspectNodeFeatures(n *widgets.Node) {
	f := featuresOf(n)
	r.hasAnchors = r.hasAnchors || f.anchors
	r.hasCursorAnchors = r.hasCursorAnchors || f.cursorAnchors
	r.hasVirtualLists = r.hasVirtualLists || f.virtualLists
	r.hasTabs = r.hasTabs || f.tabs
	r.hasTooltips = r.hasTooltips || f.tooltips
	r.focusLifecycle.hasAuto = r.focusLifecycle.hasAuto || f.autoFocus
	r.focusLifecycle.hasEvents = r.focusLifecycle.hasEvents || f.focusEvents
}

type treeFeatures struct {
	anchors, cursorAnchors, autoFocus, focusEvents bool
	virtualLists, tabs, tooltips                   bool
}

func featuresOf(n *widgets.Node) treeFeatures {
	f := treeFeatures{
		virtualLists: n.Type == "virtual_list",
		tabs:         n.Type == "tabs",
		tooltips:     n.Type == "tooltip",
		autoFocus:    widgets.Flag(n, "auto_focus"),
		focusEvents:  widgets.Str(n, "on_focus", "") != "" || widgets.Str(n, "on_blur", "") != "",
	}
	if widgets.HasAnchor(n) {
		f.anchors = true
		spec, _ := n.Props["anchor"].(map[string]any)
		f.cursorAnchors = spec["placement"] == core.AnchorCursor
	}
	return f
}

func (r *Runtime) validateActions() error {
	r.focusLifecycle.hasAuto = false
	r.focusLifecycle.hasEvents = false
	r.hasAnchors, r.hasCursorAnchors, r.hasVirtualLists = false, false, false
	r.hasTabs, r.hasTooltips = false, false
	for n := range widgets.Ordered(r.Root) {
		if !widgets.HasAnchor(n) {
			n.Cache.AnchorUnresolved = false
		}
		r.inspectNodeFeatures(n)
		if err := r.validateNodeActions(n); err != nil {
			widgets.SetErrorNodePath(r.Root, err)
			return err
		}
	}
	return r.validateKeymapActions()
}

func (r *Runtime) validateKeymapActions() error {
	for key, action := range r.keymap {
		if !r.hasAction(action) {
			return fmt.Errorf("unknown keymap action: %s (key %q)", action, key)
		}
	}
	return nil
}

func (r *Runtime) validateNodeActions(n *widgets.Node) error {
	for _, key := range []string{"on_click", "on_close", "on_backdrop_click", "on_focus", "on_blur", "on_select", "on_highlight", "on_expand", "on_submit", "on_cancel", "on_change", "on_navigate", "on_timeout", "on_key", "on_mouse", "on_hover", "on_leave"} {
		if action := widgets.Str(n, key, ""); action != "" && !r.hasAction(action) {
			return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: key, Err: errors.New("unknown action: " + action)}
		}
	}
	if km, ok := n.Props["keymap"].(map[string]any); ok {
		for key, action := range km {
			if s, ok := action.(string); ok && s != "" && !r.hasAction(s) {
				return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: "keymap", Err: fmt.Errorf("unknown action: %s (key %q)", s, key)}
			}
		}
	}
	if n.Type == "help" {
		keys, _ := n.Props["keys"].([]any)
		for _, value := range keys {
			binding, _ := value.(map[string]any)
			action, _ := binding["action"].(string)
			if action != "" && !r.hasAction(action) {
				return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: "keys", Err: errors.New("unknown action: " + action)}
			}
		}
	}
	return nil
}

func (r *Runtime) renderViewFunc(budget time.Duration) (*widgets.Node, *memoRender, error) {
	r.inRender = true
	defer func() { r.inRender = false; r.memoRender = nil }()
	if r.luaRender == nil {
		next := r.ViewFunc(r)
		return next, r.memoRender, nil
	}
	next, err := r.luaRender.CallWithBudget(r.L, budget, r.Data, r.luaStyles, r.luaMemo, func(root *widgets.Node) error {
		return r.resolveSlots(root, true)
	})
	return next, r.memoRender, err
}

func (r *Runtime) luaMemo(key string, build func() *widgets.Node) (*widgets.Node, error) {
	node := r.Memo(key, build)
	return node, r.memoRender.err
}

func (r *Runtime) reconcileView(prev *Runtime) (memoCache, error) {
	return r.reconcileViewWithBudget(prev, scriptlua.ActionBudget)
}

func (r *Runtime) reconcileViewWithBudget(prev *Runtime, budget time.Duration) (memoCache, error) {
	readsViewport := r.readsViewport
	r.readsViewport = false
	success := false
	defer func() {
		if !success {
			r.readsViewport = readsViewport
		}
	}()
	next, memo, err := r.renderViewFunc(budget)
	if err != nil {
		return memoCache{}, err
	}
	if memo != nil {
		cache, err := r.reconcileMemo(next, memo, prev)
		success = err == nil
		return cache, err
	}
	if next == nil {
		return memoCache{}, errors.New("view function returned nil root")
	}
	if r.luaRender != nil {
		err = r.reconcileOwned(next, prev, len(r.slotBuilders) != 0)
	} else {
		err = r.reconcileWithPrevious(next, prev)
	}
	success = err == nil
	return memoCache{}, err
}

func (r *Runtime) commitView(prev *Runtime) error {
	return r.commitViewWithBudget(prev, scriptlua.ActionBudget)
}

func (r *Runtime) commitViewWithBudget(prev *Runtime, budget time.Duration) error {
	cache, err := r.reconcileViewWithBudget(prev, budget)
	if err != nil {
		return err
	}
	r.memo = cache
	return nil
}

func (r *Runtime) reconcileWithPrevious(next *widgets.Node, prev *Runtime) error {
	if next == nil {
		return errors.New("nil view root")
	}
	if err := widgets.CheckTreeShape(next); err != nil {
		return err
	}
	cloned := widgets.CloneNode(next)
	if len(r.slotBuilders) != 0 {
		if err := r.resolveSlots(cloned, true); err != nil {
			return err
		}
	}
	return r.reconcileOwned(cloned, prev, true)
}

func (r *Runtime) reconcileOwned(root *widgets.Node, prev *Runtime, sanitize bool) error {
	widgets.AutoAssignIDs(root)
	candidate := *r
	candidate.GoActions = cloneGoActions(r.GoActions)
	candidate.focusStack = slices.Clone(r.focusStack)
	if err := candidate.bindInlineActions(root); err != nil {
		return err
	}
	if sanitize {
		if err := sanitizeGoTreeProps(root); err != nil {
			return err
		}
	}
	ids, err := validateTree(root)
	if err != nil {
		return err
	}
	candidate.Root = root
	candidate.treeIndex = nil
	if err := candidate.validateActions(); err != nil {
		return err
	}
	candidate.Nodes = ids
	return r.commitReconciled(candidate, prev, false)
}

func (r *Runtime) commitReconciled(candidate Runtime, prev *Runtime, reuse bool) error {
	candidate.Data = state.CloneData(r.Data)
	if err := candidate.restoreState(prev, reuse); err != nil {
		return err
	}
	if err := core.ValidateModel(candidate.Data); err != nil {
		return err
	}
	if reuse && candidate.needsFocusLayout() && candidate.layoutSizeKnown && !candidate.inAction {
		candidate.reconcilePreviewFocus(prev, nil)
	} else {
		candidate.reconcileTreeFocus(prev)
	}
	baseRev := r.Revision
	if prev != nil {
		baseRev = prev.Revision
	}
	candidate.Revision = baseRev + 1
	candidate.structureRev++
	candidate.layoutValid = false
	*r = candidate
	if !r.inAction {
		r.markDevBindings()
	}
	return nil
}

func (r *Runtime) syncBoundWidgets() {
	for id, n := range r.Nodes {
		if n.Type == "input" || n.Type == "textarea" {
			if key := widgets.Str(n, "bind", ""); key != "" {
				s := r.State[id]
				if s == nil {
					continue
				}
				raw, exists := r.Data[key]
				if !exists || raw == nil {
					if s.Value != "" {
						s = state.CloneWidgetState(s)
						setBoundValue(s, "")
						r.State[id] = s
					}
				} else if v, ok := raw.(string); ok && v != s.Value {
					s = state.CloneWidgetState(s)
					setBoundValue(s, v)
					r.State[id] = s
				}
			}
		}
	}
}

func setBoundValue(s *state.WidgetState, value string) {
	s.Value = value
	s.Cursor = max(0, min(s.Cursor, len(s.EditorClusters())))
	s.Anchor = -1
	s.ClearLiveMarks()
}

func (r *Runtime) EditorSpans(id string) []core.EditorSpan {
	n, s := r.Nodes[id], r.State[id]
	if n == nil || s == nil || widgets.IsSensitiveNode(n) {
		return nil
	}
	if live := s.LiveMarks(); live != nil {
		return slices.Clone(live.Spans)
	}
	return nil
}

func sameWidgetIdentity(before, n *widgets.Node) bool {
	if before == nil || before.Type != n.Type {
		return false
	}
	if before != n && (n.Type == "input" || n.Type == "textarea") {
		return widgets.Str(before, "bind", "") == widgets.Str(n, "bind", "")
	}
	return true
}

func initialWidgetState(n *widgets.Node) *state.WidgetState {
	s := &state.WidgetState{Anchor: -1, Selected: max(0, int(widgets.Num(n, "selected", 0)))}
	if def, ok := widgets.DefaultRegistry().Lookup(n.Type); ok && def.InitialValue != nil {
		s.Value = def.InitialValue(n)
	}
	return s
}

func (r *Runtime) ReconcileTree(next *widgets.Node) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	return r.focusEvent(func() error {
		if err := r.reconcileWithPrevious(next, r); err != nil {
			return err
		}
		if !r.inAction {
			r.memo = memoCache{}
		}
		return nil
	})
}

func (r *Runtime) snapshotBoundStates() map[string]*state.WidgetState {
	if r.ViewFunc == nil {
		return nil
	}
	var snap map[string]*state.WidgetState
	for id, n := range r.Nodes {
		if (n.Type == "input" || n.Type == "textarea") && widgets.Str(n, "bind", "") != "" && r.State[id] != nil {
			if snap == nil {
				snap = make(map[string]*state.WidgetState)
			}
			snap[id] = r.State[id]
		}
	}
	return snap
}

func (r *Runtime) restoreBoundStates(snap map[string]*state.WidgetState) {
	for id, s := range snap {
		r.State[id] = s
	}
}

func (r *Runtime) restore(old *Runtime) error {
	return r.restoreState(old, false)
}

func (r *Runtime) restoreState(old *Runtime, reuse bool) error {
	r.State = make(map[string]*state.WidgetState, len(r.Nodes))
	for id, n := range r.Nodes {
		var before *widgets.Node
		if old != nil {
			before = old.Nodes[id]
		}
		var s *state.WidgetState
		shared := false
		if sameWidgetIdentity(before, n) && old.State[id] != nil {
			shared = reuse && before == n
			s = old.State[id]
			if !shared {
				s = state.CloneWidgetState(s)
			}
			if !reuse && n.Type == "custom" {
				inheritCustomCursor(n, before)
			}
		} else {
			s = initialWidgetState(n)
		}
		if prop := widgets.ControlProperty(n); prop != "" {
			s = widgets.ReconcileControl(n, prop, s)
			if key := widgets.Str(n, "bind", ""); key != "" && widgets.Str(before, "bind", "") != key {
				if _, exists := r.Data[key]; !exists {
					r.Data[key] = widgets.ControlDefault(n, prop)
				}
			}
		} else if b := widgets.Str(n, "bind", ""); b != "" {
			if v, ok := r.Data[b].(string); ok {
				if v != s.Value {
					if shared {
						s = state.CloneWidgetState(s)
					}
					setBoundValue(s, v)
				}
			} else if _, exists := r.Data[b]; !exists {
				if widgets.Str(before, "bind", "") == b {
					if s.Value != "" || s.Cursor != 0 || s.Anchor != -1 {
						if shared {
							s = state.CloneWidgetState(s)
						}
						setBoundValue(s, "")
					}
				} else {
					r.Data[b] = s.Value
				}
			}
		}
		if err := editors.ReconcileMarks(n, before, s); err != nil {
			return err
		}
		if n.Type == "split" {
			s = widgets.ReconcileSplit(n, s)
		}
		r.State[id] = s
	}
	if old != nil {
		r.Focus = old.Focus
		return nil
	}
	r.Focus = ""
	for n := range widgets.VisibleNodes(r.Root) {
		if !widgets.Focusable(n) {
			continue
		}
		r.Focus = n.ID
		break
	}
	return nil
}

func inheritCustomCursor(node, before *widgets.Node) {
	if before != nil && before.Type == node.Type {
		node.Cache.CustomCursorX, node.Cache.CustomCursorY = before.Cache.CustomCursorX, before.Cache.CustomCursorY
		node.Cache.CustomCursorSet = before.Cache.CustomCursorSet
	}
}
