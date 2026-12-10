package layout

import (
	"math"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type wrapBox struct {
	start, main, cross int
}

func (m measurePass) wrapFlex(n *widgets.Node, children []*widgets.Node, inner core.Rect, place func(*widgets.Node, core.Rect)) float64 {
	row := widgets.Str(n, "direction", n.Type) == "row"
	axis, crossAxis, main, cross := "height", "width", inner.H, inner.W
	if row {
		axis, crossAxis, main, cross = "width", "height", inner.W, inner.H
	}
	gap := widgets.Num(n, "gap", 0)
	bases := make([]float64, len(children))
	sizes := make([]float64, len(children))
	margins := make([]core.Sides, len(children))
	boxes := make([]wrapBox, len(children))
	for i, child := range children {
		w, h := m.intrinsic(child)
		basis := w
		if !row {
			margin := widgets.PropSides(child, "margin")
			w = Bounded(child, "width", SizeProp(child, "width", cross, w), cross)
			h = m.measuredHeight(child, min(max(0, cross-margin.Horizontal()), int(math.Round(w))))
			basis = h
		}
		bases[i] = SizeProp(child, "basis", main, SizeProp(child, axis, main, basis))
		sizes[i] = Bounded(child, axis, bases[i], main)
		margins[i] = widgets.PropSides(child, "margin")
	}
	crossOffset, mainExtent := 0.0, 0.0
	for start := 0; start < len(children); {
		end, used := endOfFlexLine(sizes, margins, start, main, row, gap)
		offset, spacing := 0.0, gap
		if main >= 0 {
			offset, spacing = distributeFlex(n, children[start:end], bases[start:end], sizes[start:end], margins[start:end], main, row, gap)
		}
		lineCross := m.measureFlexLine(children[start:end], sizes[start:end], margins[start:end], boxes[start:end], row, cross, crossAxis, offset, spacing)
		if place != nil {
			placeWrappedLine(n, children[start:end], margins[start:end], boxes[start:end], inner, row, lineCross, int(math.Round(crossOffset)), place)
		}
		crossOffset += float64(lineCross)
		if end < len(children) {
			crossOffset += gap
		}
		mainExtent = max(mainExtent, used)
		start = end
	}
	if row {
		return math.Round(crossOffset)
	}
	return math.Round(mainExtent)
}

func endOfFlexLine(sizes []float64, margins []core.Sides, start, main int, row bool, gap float64) (int, float64) {
	used := 0.0
	for i := start; i < len(sizes); i++ {
		lead, trail := axisSides(margins[i], row)
		outer := sizes[i] + float64(lead+trail)
		if i > start {
			outer += gap
			if main >= 0 && used+outer > float64(main) {
				return i, used
			}
		}
		used += outer
	}
	return len(sizes), used
}

func (m measurePass) measureFlexLine(children []*widgets.Node, sizes []float64, margins []core.Sides, boxes []wrapBox, row bool, cross int, crossAxis string, offset, gap float64) int {
	lineCross := 0
	for i, child := range children {
		lead, trail := axisSides(margins[i], row)
		offset += float64(lead)
		start, end := int(math.Round(offset)), int(math.Round(offset+sizes[i]))
		offset += sizes[i] + float64(trail) + gap
		w, _ := m.intrinsic(child)
		if row {
			w = m.measuredHeight(child, end-start)
		}
		preference := Bounded(child, crossAxis, SizeProp(child, crossAxis, cross, w), cross)
		crossSize := int(math.Round(preference))
		boxes[i] = wrapBox{start: start, main: end - start, cross: crossSize}
		lead, trail = axisSides(margins[i], !row)
		lineCross = max(lineCross, crossSize+lead+trail)
	}
	return lineCross
}

func placeWrappedLine(n *widgets.Node, children []*widgets.Node, margins []core.Sides, boxes []wrapBox, inner core.Rect, row bool, lineCross, origin int, place func(*widgets.Node, core.Rect)) {
	axis, cross := "width", inner.W
	if row {
		axis, cross = "height", inner.H
	}
	for i, child := range children {
		box := boxes[i]
		lead, trail := axisSides(margins[i], !row)
		align := childAlign(n, child)
		if align == "stretch" && autoSize(child, axis) {
			box.cross = int(math.Round(Bounded(child, axis, float64(lineCross-lead-trail), cross)))
		}
		crossStart := origin + lead + alignOffset(align, max(0, lineCross-lead-trail-box.cross))
		rect := core.Rect{X: inner.X + crossStart, Y: inner.Y + box.start, W: box.cross, H: box.main}
		if row {
			rect = core.Rect{X: inner.X + box.start, Y: inner.Y + crossStart, W: box.main, H: box.cross}
		}
		place(child, rect)
	}
}
