package runtime

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func (r *Runtime) changeControl(n *widgets.Node, prop string, value any) error {
	key := widgets.Str(n, "bind", "")
	action := widgets.Str(n, "on_change", "")
	prepare := func() error {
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
