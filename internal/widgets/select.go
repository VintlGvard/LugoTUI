package widgets

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
)

const SelectPopupKey = "select_popup"

type selectPopup struct{}

func IsSelectPopup(n *Node) bool {
	if n == nil || n.Type != "list" {
		return false
	}
	_, ok := n.InlineActions[SelectPopupKey].(selectPopup)
	return ok
}

func CompleteSelect(n *Node) {
	if n.Type != "select" || len(n.Children) != 0 {
		return
	}
	popup := &Node{
		Type: "list", Props: map[string]any{"modal": true, "backdrop": "none", "close_on_backdrop": true,
			"border": true, "show_help": false, "show_status": false, "empty_text": "No options"},
		InlineActions: map[string]any{SelectPopupKey: selectPopup{}},
	}
	if n.ID != "" {
		popup.ID = core.GeneratedIDBase(n.ID, "options", nil, 0)
	}
	popup.Cache.AnchorUnresolved = true
	n.Children = []*Node{popup}
}

func Select(bind string, options ...core.ChoiceOption) *Node {
	n := NewNode("select").Options(options...)
	if bind != "" {
		n.Bind(bind)
	}
	return n
}

func SelectOpen(s *state.WidgetState) bool {
	return s != nil && s.Primitive != nil && s.Primitive.PopupOpen
}

func SelectValue(ctx *Context, n *Node) string {
	p := choiceOptions(n)
	if i := p.index(ctx.ControlValue(n, "value")); i >= 0 {
		return p.options[i].Value
	}
	return ""
}

func SelectItems(n *Node) []any {
	p := choiceOptions(n)
	if p.items == nil && len(p.options) != 0 {
		p.items = make([]any, len(p.options))
		for i, option := range p.options {
			p.items[i] = map[string]any{"id": option.Value, "text": option.Label, "disabled": option.Disabled}
		}
	}
	return p.items
}

func SelectPopupSize(n *Node) (int, int) {
	p := choiceOptions(n)
	height := max(1, len(p.options)) + 2
	if Flag(n, "filterable") {
		height++
	}
	return max(14, p.width+2), min(height, 9)
}

func measureSelect(n *Node) (int, int) {
	return max(choiceOptions(n).width-2, text.TextWidth(Str(n, "placeholder", "Select…"))+2), 1
}

func paintSelect(ctx *Context, screen tcell.Screen, n *Node, st tcell.Style, cr, clip core.Rect) {
	if Flag(n, "disabled") {
		st = st.Dim(true)
	}
	p := choiceOptions(n)
	label := Str(n, "placeholder", "Select…")
	if i := p.index(ctx.ControlValue(n, "value")); i >= 0 {
		label = p.options[i].Label
	}
	terminal.Put(screen, cr.X, cr.Y, "▾", st, clip)
	terminal.Put(screen, cr.X+2, cr.Y, label, st, clip)
}

func handleSelect(ctx *Context, n *Node, e *tcell.EventKey) (bool, error) {
	if !activationKey(e) && e.Key() != tcell.KeyDown {
		return false, nil
	}
	return true, activateSelect(ctx, n)
}

func activateSelect(ctx *Context, n *Node) error {
	if !Focusable(n) || !ResolveOverlayIndex(ctx).InScope(n) || ctx.ChangeControl == nil {
		return nil
	}
	return ctx.ChangeControl(n, "open", true)
}
