package runtime

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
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
		return nil, err
	}
	return nodes, nil
}

func sanitizeGoTreeProps(root *widgets.Node) error {
	for node := range widgets.Ordered(root) {
		for key, value := range node.Props {
			cloned, err := core.CloneValue(value)
			if err != nil {
				return &core.NodeError{NodeID: node.ID, NodeType: node.Type, NodeRef: node, Property: key, Err: err}
			}
			node.Props[key] = cloned
		}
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
	if r.GoActions == nil {
		r.GoActions = map[string]GoActionFunc{}
	}
	for k := range r.inlineActionKeys {
		delete(r.GoActions, k)
	}
	r.inlineActionKeys = make(map[string]struct{})
	r.inlineActionsDirty = false
	for node := range widgets.Ordered(root) {
		if err := r.bindNodeInline(node, true); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runtime) bindNodeInline(n *widgets.Node, register bool) error {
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
		fn, supported := wrapInlineAction(raw)
		if !supported {
			return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: prop, Err: fmt.Errorf("unsupported inline action type %T", raw)}
		}
		if fn == nil {
			continue
		}
		prefix := "__inline:" + n.ID + ":"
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
		if register {
			r.GoActions[action] = fn
			r.inlineActionKeys[action] = struct{}{}
		}
	}
	return nil
}

func (r *Runtime) inspectNodeFeatures(n *widgets.Node) {
	if widgets.HasAnchor(n) {
		r.hasAnchors = true
		spec, _ := n.Props["anchor"].(map[string]any)
		r.hasCursorAnchors = r.hasCursorAnchors || spec["placement"] == core.AnchorCursor
	}
	r.focusLifecycle.hasAuto = r.focusLifecycle.hasAuto || widgets.Flag(n, "auto_focus")
	r.focusLifecycle.hasEvents = r.focusLifecycle.hasEvents ||
		widgets.Str(n, "on_focus", "") != "" || widgets.Str(n, "on_blur", "") != ""
}

func (r *Runtime) validateActions() error {
	r.focusLifecycle.hasAuto = false
	r.focusLifecycle.hasEvents = false
	r.hasAnchors, r.hasCursorAnchors = false, false
	for n := range widgets.Ordered(r.Root) {
		if !widgets.HasAnchor(n) {
			n.Cache.AnchorUnresolved = false
		}
		r.inspectNodeFeatures(n)
		if err := r.validateNodeActions(n); err != nil {
			return err
		}
	}
	for key, action := range r.keymap {
		if !r.hasAction(action) {
			return fmt.Errorf("unknown keymap action: %s (key %q)", action, key)
		}
	}
	return nil
}

func (r *Runtime) validateNodeActions(n *widgets.Node) error {
	for _, key := range []string{"on_click", "on_close", "on_backdrop_click", "on_focus", "on_blur", "on_select", "on_submit", "on_change", "on_navigate", "on_timeout", "on_key", "on_mouse", "on_hover", "on_leave"} {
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

func (r *Runtime) renderViewFunc() *widgets.Node {
	r.inRender = true
	defer func() { r.inRender = false }()
	return r.ViewFunc(r)
}

func (r *Runtime) reconcileRoot(next *widgets.Node) error {
	return r.reconcileWithPrevious(next, r)
}

func (r *Runtime) reconcileWithPrevious(next *widgets.Node, prev *Runtime) error {
	if next == nil {
		return errors.New("nil view root")
	}
	if err := widgets.CheckTreeShape(next); err != nil {
		return err
	}
	cloned := widgets.CloneNode(next)
	widgets.AutoAssignIDs(cloned)
	candidate := *r
	candidate.GoActions = cloneGoActions(r.GoActions)
	candidate.focusStack = slices.Clone(r.focusStack)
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
	candidate.treeIndex = nil
	if err := candidate.validateActions(); err != nil {
		return err
	}
	candidate.Nodes = ids
	candidate.State = map[string]*state.WidgetState{}
	candidate.Data = state.CloneData(r.Data)
	candidate.restore(prev)
	if err := core.ValidateModel(candidate.Data); err != nil {
		return err
	}
	candidate.reconcileTreeFocus(prev)
	baseRev := r.Revision
	if prev != nil {
		baseRev = prev.Revision
	}
	candidate.Revision = baseRev + 1
	candidate.structureRev++
	candidate.layoutValid = false
	*r = candidate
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
						s.Value = ""
						s.Cursor = 0
						s.Anchor = -1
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
	s.Cursor = max(0, min(s.Cursor, len(text.Graphemes(value))))
	s.Anchor = -1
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
	return r.focusEvent(func() error { return r.reconcileRoot(next) })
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
			snap[id] = state.CloneWidgetState(r.State[id])
		}
	}
	return snap
}

func (r *Runtime) restoreBoundStates(snap map[string]*state.WidgetState) {
	for id, s := range snap {
		r.State[id] = s
	}
}

func (r *Runtime) restore(old *Runtime) {
	for id, n := range r.Nodes {
		s := initialWidgetState(n)
		if old != nil && old.Nodes[id] != nil && old.Nodes[id].Type == n.Type && old.State[id] != nil {
			s = state.CloneWidgetState(old.State[id])
			if n.Type == "custom" {
				cache := &old.Nodes[id].Cache
				n.Cache.CustomCursorX, n.Cache.CustomCursorY = cache.CustomCursorX, cache.CustomCursorY
				n.Cache.CustomCursorSet = cache.CustomCursorSet
			}
		}
		r.State[id] = s
		if b := widgets.Str(n, "bind", ""); b != "" {
			if v, ok := r.Data[b].(string); ok {
				if v != s.Value {
					setBoundValue(s, v)
				}
			} else if _, exists := r.Data[b]; !exists {
				if old != nil && old.Nodes[id] != nil && widgets.Str(old.Nodes[id], "bind", "") == b {
					s.Value = ""
					s.Cursor = 0
					s.Anchor = -1
				} else {
					r.Data[b] = s.Value
				}
			}
		}
	}
	if old != nil {
		r.Focus = old.Focus
		return
	}
	r.Focus = ""
	for n := range widgets.VisibleNodes(r.Root) {
		if !widgets.Focusable(n) {
			continue
		}
		r.Focus = n.ID
		break
	}
}
