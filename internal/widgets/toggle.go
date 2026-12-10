package widgets

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

func ControlProperty(n *Node) string {
	switch n.Type {
	case "checkbox", "switch":
		return "checked"
	case "radio_group", "select":
		return "value"
	case "tabs":
		return "active"
	default:
		return ""
	}
}

func ControlDefault(n *Node, prop string) any {
	if value := n.Props[prop]; value != nil {
		return value
	}
	if prop == "checked" {
		return false
	}
	return ""
}

func ReconcileControl(n *Node, prop string, s *state.WidgetState) *state.WidgetState {
	if s.Primitive == nil || s.Primitive.Control == nil {
		return s
	}
	v := s.Primitive.Control
	if v.Property == prop && Str(n, "bind", "") == "" && state.EqualValue(v.Declared, n.Props[prop]) {
		return s
	}
	s = state.CloneWidgetState(s)
	s.Primitive.Control = nil
	return s
}

func (c *Context) ControlValue(n *Node, prop string) any {
	return ResolveControlValue(n, prop, c.Data, c.State[n.ID])
}

func ResolveControlValue(n *Node, prop string, data map[string]any, s *state.WidgetState) any {
	if key := Str(n, "bind", ""); key != "" {
		if value, ok := data[key]; ok {
			return value
		}
	} else if s != nil && s.Primitive != nil {
		if v := s.Primitive.Control; v != nil && v.Property == prop && state.EqualValue(v.Declared, n.Props[prop]) {
			return v.Value
		}
	}
	return ControlDefault(n, prop)
}

func toggleValue(n *Node, value any) bool {
	if checked, ok := value.(bool); ok {
		return checked
	}
	return Flag(n, "checked")
}

func activationKey(e *tcell.EventKey) bool {
	return e.Key() == tcell.KeyEnter || e.Key() == tcell.KeyRune && e.Rune() == ' '
}

func handleToggle(ctx *Context, n *Node, e *tcell.EventKey) (bool, error) {
	if !activationKey(e) {
		return false, nil
	}
	return true, activateToggle(ctx, n)
}

func activateToggle(ctx *Context, n *Node) error {
	if !Focusable(n) || !ResolveOverlayIndex(ctx).InScope(n) {
		return nil
	}
	return ctx.ChangeControl(n, "checked", !toggleValue(n, ctx.ControlValue(n, "checked")))
}

func toggleMark(n *Node, checked bool) string {
	if n.Type == "switch" {
		if checked {
			return "[on ]"
		}
		return "[off]"
	}
	if checked {
		return "[x]"
	}
	return "[ ]"
}

func measureToggleLabel(n *Node, label string) string {
	if label = Str(n, "label", label); label != "" {
		return toggleMark(n, false) + " " + label
	}
	return toggleMark(n, false)
}

func paintToggle(state PaintState, screen tcell.Screen, n *Node, st tcell.Style, cr, clip core.Rect) {
	if Flag(n, "disabled") {
		st = st.Dim(true)
	}
	mark := toggleMark(n, toggleValue(n, state.ControlValue(n, "checked")))
	terminal.Put(screen, cr.X, cr.Y, mark, st, clip)
	terminal.Put(screen, cr.X+len(mark)+1, cr.Y, Str(n, "label", Str(n, "text", "")), st, clip)
}

func Checkbox(bind string, label ...string) *Node { return toggle("checkbox", bind, label) }
func Switch(bind string, label ...string) *Node   { return toggle("switch", bind, label) }

func toggle(kind, bind string, label []string) *Node {
	n := NewNode(kind)
	if bind != "" {
		n.Bind(bind)
	}
	if len(label) != 0 {
		n.Label(label[0])
	}
	return n
}

func (n *Node) Label(label string) *Node { return n.Prop("label", label) }
func (n *Node) Checked(value bool) *Node { return n.Prop("checked", value) }

func (n *Node) OnChangeBool(fn func(value bool)) *Node {
	if fn == nil {
		return n
	}
	return n.OnChangeBoolErr(func(value bool) error { fn(value); return nil })
}

func (n *Node) OnChangeBoolErr(fn func(value bool) error) *Node {
	if fn == nil {
		return n
	}
	return n.OnChangeFunc(func(event map[string]any) error {
		value, _ := event["value"].(bool)
		return fn(value)
	})
}
