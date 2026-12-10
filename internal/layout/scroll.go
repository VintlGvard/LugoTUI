package layout

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func scrollScrollbar(n *widgets.Node, inner core.Rect) bool {
	if inner.W < 2 {
		return false
	}
	if widgets.Flag(n, "show_scrollbar") {
		return true
	}
	if widgets.Str(n, "show_scrollbar", "") != "auto" {
		return false
	}
	insets := Insets(n)
	return MeasuredHeight(n, n.Rect.W-1)-float64(insets.Vertical()) > float64(inner.H)
}

func ApplyScroll(n *widgets.Node, states map[string]*state.WidgetState) {
	if n == nil || widgets.Flag(n, "hidden") {
		return
	}
	if n.Type == "scroll" && states[n.ID] != nil {
		st := states[n.ID]
		viewport := widgets.ChildViewport(n)
		applyScrollOffset(n, st, viewport)
		if st.Scroll != 0 || st.ScrollX != 0 {
			for _, child := range n.Children {
				translateScroll(child, viewport.Intersect(n.Clip), st.ScrollX, st.Scroll)
			}
		}
	}
	for _, c := range n.Children {
		ApplyScroll(c, states)
	}
}

func translateScroll(n *widgets.Node, parentClip core.Rect, x, y int) {
	if widgets.IsPortalNode(n) || widgets.Flag(n, "hidden") {
		return
	}
	n.Rect.X -= x
	n.Rect.Y -= y
	n.Clip = n.Rect.Intersect(parentClip)
	clip := widgets.ChildViewport(n).Intersect(n.Clip)
	for _, child := range n.Children {
		translateScroll(child, clip, x, y)
	}
}

func applyScrollOffset(n *widgets.Node, st *state.WidgetState, viewport core.Rect) {
	if st.ScrollBox == nil {
		st.ScrollBox = &state.ScrollState{}
	}
	box := st.ScrollBox
	maxY := max(0, n.Cache.ScrollExtent-viewport.H)
	maxX := max(0, n.Cache.ScrollExtentX-viewport.W)
	propX := int(widgets.Num(n, "scroll_x", 0))
	if !box.Measured || box.PropX != propX {
		st.ScrollX = propX
	}
	if pending := box.Pending; pending != nil {
		if pending.SetX {
			st.ScrollX = pending.X
		}
		st.Scroll = pending.Y
		if pending.Bottom {
			st.Scroll = maxY
		}
		box.Pending = nil
	} else if widgets.Flag(n, "sticky_bottom") && (!box.Measured || box.Following && st.Scroll == box.MaxY) {
		st.Scroll = maxY
	}
	st.Scroll = min(maxY, max(0, st.Scroll))
	st.ScrollX = min(maxX, max(0, st.ScrollX))
	box.MaxX, box.MaxY = maxX, maxY
	box.PropX, box.Measured, box.Following = propX, true, st.Scroll == maxY
}

func MoveScroll(st *state.WidgetState, x, y int) bool {
	oldX, oldY := st.ScrollX, st.Scroll
	switch box := st.ScrollBox; {
	case box == nil || !box.Measured:
		st.Scroll = max(0, y)
	default:
		st.ScrollX = min(box.MaxX, max(0, x))
		st.Scroll = min(box.MaxY, max(0, y))
		box.Following = st.Scroll == box.MaxY
	}
	return oldX != st.ScrollX || oldY != st.Scroll
}
