package widgets

import (
	"errors"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
)

func Tooltip(id, target, text string) *Node {
	return NewNode("tooltip").SetID(id).Text(text).AnchorTo(target, core.AnchorBelow)
}

func (n *Node) TooltipDelay(milliseconds int) *Node { return n.Prop("delay", milliseconds) }

func ValidateTooltip(n *Node) error {
	if !HasAnchor(n) || len(n.Children) != 0 || Flag(n, "modal") || Flag(n, "focusable") || n.RawKey != nil ||
		n.RawMouse != nil || n.PasteFn != nil || Str(n, "backdrop", "") != "" {
		return errors.New("tooltip must be a non-modal, non-focusable leaf with an anchor")
	}
	return nil
}

func TooltipDelayMS(n *Node) int { return int(Num(n, "delay", 350)) }

func TooltipTTLMS(n *Node) int { return int(Num(n, "ttl", 0)) }

func TooltipVisible(n *Node, st *state.WidgetState, target *Node, viewport core.Rect) bool {
	if st == nil || st.Primitive == nil {
		return false
	}
	tip := st.Primitive.Tooltip
	return tip != nil && tip.Shown && !tip.Dismissed && tip.Target == target.ID && tip.Bounds == target.Clip &&
		tip.Width == viewport.W && tip.Height == viewport.H && tip.DelayMS == TooltipDelayMS(n) && tip.TTLMS == TooltipTTLMS(n)
}
