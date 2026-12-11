package layout

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func (m measurePass) scrollScrollbar(n *widgets.Node, inner core.Rect) bool {
	if widgets.Flag(n, "show_scrollbar") {
		return inner.W > 0
	}
	if inner.W < 2 || widgets.Str(n, "show_scrollbar", "") != "auto" {
		return false
	}
	insets := Insets(n)
	return m.measuredHeight(n, n.Rect.W-1)-float64(insets.Vertical()) > float64(inner.H)
}

func ApplyScroll(n *widgets.Node, states map[string]*state.WidgetState) {
	if n == nil || widgets.Hidden(n) {
		return
	}
	if n.Type == "scroll" && states[n.ID] != nil {
		st := states[n.ID]
		viewport := widgets.ChildViewport(n)
		applyScrollOffset(n, st, viewport)
		if st.Scroll != 0 || st.ScrollX != 0 {
			for _, child := range n.Children {
				TranslateScrolled(child, viewport.Intersect(n.Clip), st.ScrollX, st.Scroll)
			}
		}
	}
	if n.Type == "viewport" && states[n.ID] != nil {
		applyViewportScroll(n, states[n.ID])
	}
	for _, c := range n.Children {
		ApplyScroll(c, states)
	}
}

func applyViewportScroll(n *widgets.Node, st *state.WidgetState) {
	cr := widgets.ViewportArea(n)
	old := widgets.CachedViewport(st)
	p := widgets.PrepareViewport(n, st, cr.W, cr.H)
	n.Cache.ScrollExtent, n.Cache.ScrollExtentX = p.Len(), p.Width()
	if box := st.ScrollBox; box != nil && box.Measured && box.Pending == nil && !FollowsBottom(n, st) {
		st.Scroll = p.RetainAnchor(old, st.Scroll)
	}
	applyScrollOffset(n, st, widgets.ViewportBody(n, p))
}

func FollowsBottom(n *widgets.Node, st *state.WidgetState) bool {
	box := st.ScrollBox
	return widgets.Flag(n, "sticky_bottom") && (box == nil || !box.Measured || box.Following && st.Scroll == box.MaxY)
}

func TranslateScrolled(n *widgets.Node, parentClip core.Rect, x, y int) {
	if widgets.IsPortalNode(n) || widgets.Flag(n, "hidden") {
		return
	}
	n.Rect.X -= x
	n.Rect.Y -= y
	n.Clip = n.Rect.Intersect(parentClip)
	clip := widgets.ChildViewport(n).Intersect(n.Clip)
	for _, child := range n.Children {
		TranslateScrolled(child, clip, x, y)
	}
}

func applyScrollOffset(n *widgets.Node, st *state.WidgetState, viewport core.Rect) {
	if st.ScrollBox == nil {
		st.ScrollBox = &state.ScrollState{}
	}
	box := st.ScrollBox
	maxY := ScrollLimit(n.Cache.ScrollExtent, viewport.H)
	maxX := ScrollLimit(n.Cache.ScrollExtentX, viewport.W)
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
	} else if FollowsBottom(n, st) {
		st.Scroll = maxY
	}
	commitScrollLimits(st, maxX, maxY, propX)
}

func ScrollLimit(extent, viewport int) int { return max(0, extent-viewport) }

func ApplyLeafScroll(n *widgets.Node, st *state.WidgetState, viewport core.Rect, extent, offset int) {
	if st.ScrollBox == nil {
		st.ScrollBox = &state.ScrollState{}
	}
	n.Cache.ScrollExtent, n.Cache.ScrollExtentX = extent, viewport.W
	st.Scroll, st.ScrollX = offset, 0
	st.ScrollBox.Pending = nil
	commitScrollLimits(st, 0, ScrollLimit(extent, viewport.H), 0)
}

func commitScrollLimits(st *state.WidgetState, maxX, maxY, propX int) {
	st.Scroll = min(maxY, max(0, st.Scroll))
	st.ScrollX = min(maxX, max(0, st.ScrollX))
	box := st.ScrollBox
	box.MaxX, box.MaxY = maxX, maxY
	box.PropX, box.Measured, box.Following = propX, true, st.Scroll == maxY
}

func MoveScroll(st *state.WidgetState, x, y int) bool {
	oldX, oldY := st.ScrollX, st.Scroll
	switch box := st.ScrollBox; {
	case box == nil || !box.Measured:
		st.ScrollX = max(0, x)
		st.Scroll = max(0, y)
	default:
		st.ScrollX = min(box.MaxX, max(0, x))
		st.Scroll = min(box.MaxY, max(0, y))
		box.Following = st.Scroll == box.MaxY
	}
	return oldX != st.ScrollX || oldY != st.Scroll
}

func JumpScrollbar(n *widgets.Node, st *state.WidgetState, x, y int) bool {
	cr := widgets.ViewportArea(n)
	if !n.Cache.Scrollbar || cr.W < 1 || x != cr.X+cr.W-1 || y < cr.Y || y >= cr.Y+cr.H || st.ScrollBox == nil {
		return false
	}
	offset := int(int64(y-cr.Y) * int64(st.ScrollBox.MaxY) / int64(max(1, cr.H-1)))
	MoveScroll(st, st.ScrollX, offset)
	return true
}
