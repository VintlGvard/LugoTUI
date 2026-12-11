package layout

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func (m measurePass) measureTabs(n *widgets.Node, width int) (w, h float64) {
	barW, count := widgets.TabHeaderSize(n)
	vertical := widgets.Str(n, "axis", "") == "vertical"
	bodyWidth := width
	if width >= 0 {
		_, body := widgets.TabRects(n, core.Rect{W: width, H: 1})
		bodyWidth = body.W
	}
	for _, pane := range n.Children {
		if widgets.Flag(pane, "disabled") || widgets.Flag(pane, "hidden") {
			continue
		}
		var pw, ph float64
		if width == intrinsicWidth {
			pw, ph = m.intrinsic(pane)
			pw = SizeProp(pane, "width", 0, pw)
		} else {
			ph = m.measuredHeight(pane, bodyWidth)
		}
		w = max(w, pw)
		h = max(h, SizeProp(pane, "height", 0, ph))
	}
	if vertical {
		return w + float64(barW), max(h, float64(max(1, count)))
	}
	return max(w, float64(max(barW, len("No tabs")))), h + 1
}

func (m measurePass) placeTabs(n *widgets.Node, inner, clip, viewport core.Rect) {
	_, body := widgets.TabRects(n, inner)
	for _, pane := range n.Children {
		if !pane.Cache.LayoutInactive {
			m.placeWithViewport(pane, body, clip.Intersect(body), viewport)
			continue
		}
		if pane.Rect != (core.Rect{}) || pane.Clip != (core.Rect{}) {
			for node := range widgets.Ordered(pane) {
				node.Rect, node.Clip = core.Rect{}, core.Rect{}
			}
		}
	}
}
