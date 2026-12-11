package runtime

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func (r *Runtime) changeControl(n *widgets.Node, prop string, value any) error {
	if prop == "dialog_cancel" {
		if r.modalID != "" && widgets.Focusable(n) && r.OverlayIndex().InScope(n) {
			return r.requestModalClose(r.modalID, "cancel")
		}
		return nil
	}
	if prop == "form_action" {
		role, _ := value.(string)
		return r.formButton(n, role)
	}
	if n.Type == "select" {
		if prop == "open" {
			open, _ := value.(bool)
			return r.focusEvent(func() error { r.setSelectOpen(n, open); return nil })
		}
		ctx := r.visualContext()
		if ctx.ControlValue(n, prop) == value {
			return r.focusEvent(func() error { r.setSelectOpen(n, false); return nil })
		}
	}
	key := widgets.Str(n, "bind", "")
	action := widgets.Str(n, "on_change", "")
	prepare := func() error {
		if n.Type == "select" {
			r.setSelectOpen(n, false)
		}
		if key != "" {
			return r.set(key, value)
		}
		s := r.State[n.ID]
		if s.Primitive == nil {
			s.Primitive = &state.PrimitiveState{}
		}
		s.Primitive.Control = &state.ControlValue{Property: prop, Declared: n.Props[prop], Value: value}
		return nil
	}
	if key == "" && action == "" && prop == "checked" {
		return prepare()
	}
	var event map[string]any
	if action != "" {
		event = map[string]any{"id": n.ID, "value": value}
	}
	cmd := core.Command{ID: action, Origin: core.OriginWidget, NodeID: n.ID, Focus: r.Focus, Payload: event}
	return r.focusEvent(func() error { return r.dispatchPreparedCommand(cmd, prepare) })
}

func (r *Runtime) setSelectOpen(n *widgets.Node, open bool) {
	s := r.State[n.ID]
	if s == nil || len(n.Children) != 1 || widgets.SelectOpen(s) == open {
		return
	}
	if s.Primitive == nil {
		s.Primitive = &state.PrimitiveState{}
	}
	s.Primitive.PopupOpen = open
	r.layoutValid = false
	if open {
		if popup := r.State[n.Children[0].ID]; popup != nil {
			ctx := r.visualContext()
			if popup.Collection == nil {
				popup.Collection = &state.CollectionState{}
			}
			popup.Collection.Query, popup.Collection.Editing = "", false
			popup.Collection.ChoiceID = widgets.SelectValue(&ctx, n)
			popup.Collection.HasChoice = popup.Collection.ChoiceID != ""
			popup.Scroll, popup.Selected = 0, 0
		}
	}
}
