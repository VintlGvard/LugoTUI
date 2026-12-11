package layout

import (
	"math"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func Layout(root *widgets.Node, w, h int) error {
	(measurePass{}).layout(root, w, h)
	return nil
}

func (m measurePass) layout(root *widgets.Node, w, h int) {
	if root == nil {
		return
	}
	if m.cache == nil {
		InvalidateMeasure(root)
	} else {
		prepareMeasurement(root)
	}
	viewport := core.Rect{X: 0, Y: 0, W: max(0, w), H: max(0, h)}
	rect := viewport
	if _, maxWidth := root.Props["max_width"]; maxWidth && widgets.Str(root, "align_self", "") == "center" {
		rect.W = min(viewport.W, int(math.Round(Bounded(root, "width", SizeProp(root, "width", viewport.W, float64(viewport.W)), viewport.W))))
		rect.X = (viewport.W - rect.W) / 2
	}
	if autoHeightEditor(root) {
		rect.H = min(viewport.H, int(math.Round(Bounded(root, "height", m.measuredHeight(root, rect.W), viewport.H))))
	}
	m.placeWithViewport(root, rect, viewport, viewport)
}

func Place(n *widgets.Node, r, clip core.Rect) {
	(measurePass{}).placeWithViewport(n, r, clip, clip)
}

func (m measurePass) placeAbsoluteInRect(c *widgets.Node, container, clip, viewport core.Rect) {
	iw, ih := m.intrinsic(c)
	cw, ch := SizeProp(c, "width", container.W, iw), SizeProp(c, "height", container.H, ih)
	left, right := SizeProp(c, "left", container.W, 0), SizeProp(c, "right", container.W, 0)
	top, bottom := SizeProp(c, "top", container.H, 0), SizeProp(c, "bottom", container.H, 0)
	_, l := c.Props["left"]
	_, rr := c.Props["right"]
	_, t := c.Props["top"]
	_, b := c.Props["bottom"]
	if _, ok := c.Props["width"]; !ok && l && rr {
		cw = max(0, float64(container.W)-left-right)
	}
	cw = Bounded(c, "width", cw, container.W)
	if _, ok := c.Props["height"]; !ok && t && b {
		ch = max(0, float64(container.H)-top-bottom)
	} else if autoSize(c, "height") && widthDependentLayout(c) {
		ch = m.measuredHeight(c, int(math.Round(cw)))
	}
	ch = Bounded(c, "height", ch, container.H)
	if !l && rr {
		left = float64(container.W) - right - cw
	}
	if !t && b {
		top = float64(container.H) - bottom - ch
	}
	m.placeWithViewport(c, core.Rect{X: container.X + int(math.Round(left)), Y: container.Y + int(math.Round(top)), W: int(math.Round(cw)), H: int(math.Round(ch))}, clip, viewport)
}

func (m measurePass) placeWithViewport(n *widgets.Node, r, clip, viewport core.Rect) {
	n.Rect = r
	n.Clip = r.Intersect(clip)
	n.Cache.AnchorUnresolved = false
	n.Cache.Scrollbar = false
	if widgets.Flag(n, "hidden") {
		n.Rect.W = 0
		n.Rect.H = 0
		n.Clip = core.Rect{}
		n.Cache.ScrollExtent = 0
		n.Cache.ScrollExtentX = 0
		return
	}
	insets := Insets(n)
	inner := core.Rect{X: r.X + insets.Left, Y: r.Y + insets.Top, W: max(0, r.W-insets.Horizontal()), H: max(0, r.H-insets.Vertical())}
	isScroll := n.Type == "scroll"
	if isScroll {
		n.Cache.Scrollbar = m.scrollScrollbar(n, inner)
		inner = widgets.ChildViewport(n)
		n.Cache.ScrollExtent, n.Cache.ScrollExtentX = inner.H, inner.W
	}
	if len(n.Children) == 0 {
		return
	}
	childClip := inner.Intersect(n.Clip)
	if n.Type == "tabs" {
		m.placeTabs(n, inner, childClip, viewport)
		return
	}
	if n.Type == "split" && len(n.Children) == 2 {
		first, _, second := widgets.SplitRects(n, m.editors[n.ID], inner)
		for i, bounds := range [2]core.Rect{first, second} {
			child := n.Children[i]
			if widgets.HasAnchor(child) {
				hideAnchor(child)
			} else {
				m.placeWithViewport(child, bounds, childClip, viewport)
			}
		}
		return
	}
	row := widgets.Str(n, "direction", n.Type) == "row"
	main, cross := inner.H, inner.W
	if row {
		main, cross = inner.W, inner.H
	}
	if isScroll && widgets.Flag(n, "overflow_x") {
		intrinsic, _ := m.intrinsic(n)
		contentW := max(inner.W, int(math.Ceil(intrinsic))-insets.Horizontal())
		if row {
			main = contentW
		} else {
			cross = contentW
		}
	}
	if isScroll && !row {
		extent := max(inner.H, int(math.Ceil(m.measuredHeight(n, cross+insets.Horizontal())))-insets.Vertical())
		n.Cache.ScrollExtent = extent
		main = extent
	}
	axis, caxis := "height", "width"
	if row {
		axis, caxis = "width", "height"
	}
	children := []*widgets.Node{}
	for _, c := range n.Children {
		if widgets.HasAnchor(c) {
			hideAnchor(c)
			continue
		}
		if c.Cache.LayoutInactive || widgets.Flag(c, "hidden") || widgets.Str(c, "position", "") == "absolute" || widgets.IsPortalNode(c) {
			m.placeWithViewport(c, core.Rect{}, core.Rect{}, viewport)
			continue
		}
		children = append(children, c)
	}
	if usesTrackLayout(n) {
		if n.Type == "grid" {
			m.placeGrid(n, children, inner, childClip, viewport)
		} else {
			m.wrapFlex(n, children, inner, func(c *widgets.Node, rect core.Rect) {
				m.placeWithViewport(c, rect, childClip, viewport)
			})
		}
		m.placeOutOfFlow(n, inner, childClip, viewport)
		return
	}
	gap := widgets.Num(n, "gap", 0)
	bases := make([]float64, len(children))
	vals := make([]float64, len(children))
	margins := make([]core.Sides, len(children))
	for i, c := range children {
		iw, ih := m.intrinsic(c)
		cm := widgets.PropSides(c, "margin")
		margins[i] = cm
		_, explicitHeight := c.Props["height"]
		if !row && (!explicitHeight || widthDependentLayout(c) && autoSize(c, "height")) && widgets.Num(c, "grow", 0) == 0 {
			available := cross - cm.Horizontal()
			available = int(SizeProp(c, "width", cross, float64(available)))
			if widthDependentLayout(c) {
				available = int(math.Round(flexCrossSize(c, "width", cross, cm.Horizontal(), iw, childAlign(n, c))))
			}
			ih = m.measuredHeight(c, max(0, available))
		}
		b := ih
		if row {
			b = iw
		}
		if _, ok := c.Props[axis]; !ok && widgets.Num(c, "grow", 0) > 0 {
			b = 0
		}
		b = SizeProp(c, axis, main, b)
		b = SizeProp(c, "basis", main, b)
		bases[i] = b
		vals[i] = Bounded(c, axis, b, main)
	}
	offset, gap := distributeFlex(n, children, bases, vals, margins, main, row, gap)
	cursor := offset
	for i, c := range children {
		cm := margins[i]
		leadM, trailM := axisSides(cm, row)
		crossLead, crossTrail := axisSides(cm, !row)
		crossTotal := crossLead + crossTrail
		cursor += float64(leadM)
		start := int(math.Round(cursor))
		end := int(math.Round(cursor + vals[i]))
		iw, ih := m.intrinsic(c)
		cv := iw
		if row {
			cv = ih
			if widthDependentLayout(c) {
				cv = m.measuredHeight(c, max(0, end-start))
			}
		}
		align := childAlign(n, c)
		cs := int(math.Round(flexCrossSize(c, caxis, cross, crossTotal, cv, align)))
		off := crossLead
		switch align {
		case "center":
			off = crossLead + (cross-crossTotal-cs)/2
		case "end":
			off = cross - cs - crossTrail
		}
		cr := core.Rect{X: inner.X + off, Y: inner.Y + start, W: cs, H: max(0, end-start)}
		if row {
			cr = core.Rect{X: inner.X + start, Y: inner.Y + off, W: max(0, end-start), H: cs}
		}
		m.placeWithViewport(c, cr, childClip, viewport)
		cursor += vals[i] + float64(trailM) + gap
	}
	m.placeOutOfFlow(n, inner, childClip, viewport)
	if isScroll {
		maxBottom, maxRight := inner.Y, inner.X
		for i, c := range children {
			maxBottom = max(maxBottom, c.Rect.Y+c.Rect.H+margins[i].Bottom)
			maxRight = max(maxRight, c.Rect.X+c.Rect.W+margins[i].Right)
		}
		for _, c := range n.Children {
			if widgets.Flag(c, "hidden") || widgets.IsPortalNode(c) || widgets.Str(c, "position", "") != "absolute" {
				continue
			}
			maxBottom = max(maxBottom, c.Rect.Y+c.Rect.H)
			maxRight = max(maxRight, c.Rect.X+c.Rect.W)
		}
		n.Cache.ScrollExtent = max(inner.H, maxBottom-inner.Y)
		if widgets.Flag(n, "overflow_x") {
			n.Cache.ScrollExtentX = max(inner.W, maxRight-inner.X)
		}
	}
}

func flexUsed(sizes []float64, margins []core.Sides, row bool, gap float64) float64 {
	used := gap * float64(max(0, len(sizes)-1))
	for i, size := range sizes {
		lead, trail := axisSides(margins[i], row)
		used += size + float64(lead+trail)
	}
	return used
}

func distributeFlex(n *widgets.Node, children []*widgets.Node, bases, vals []float64, margins []core.Sides, main int, row bool, gap float64) (float64, float64) {
	axis := "height"
	if row {
		axis = "width"
	}
	remaining := float64(main) - flexUsed(vals, margins, row, gap)
	weights := make([]float64, len(children))
	for pass := 0; pass <= len(children) && math.Abs(remaining) > 0.001; pass++ {
		weight := 0.0
		clear(weights)
		for i, c := range children {
			if remaining > 0 && vals[i] < SizeProp(c, "max_"+axis, main, 1e6) {
				weights[i] = widgets.Num(c, "grow", 0)
			} else if remaining < 0 && vals[i] > SizeProp(c, "min_"+axis, main, 0) {
				defShrink := 1.0
				if c.Type == "button" {
					defShrink = 0.0
				}
				weights[i] = widgets.Num(c, "shrink", defShrink) * bases[i]
			}
			weight += weights[i]
		}
		if weight == 0 {
			break
		}
		delta := 0.0
		for i, c := range children {
			nv := Bounded(c, axis, vals[i]+remaining*weights[i]/weight, main)
			delta += nv - vals[i]
			vals[i] = nv
		}
		remaining -= delta
		if math.Abs(delta) < 0.001 {
			break
		}
	}
	free := max(0, float64(main)-flexUsed(vals, margins, row, gap))
	offset := 0.0
	switch widgets.Str(n, "justify", "start") {
	case "center":
		offset = free / 2
	case "end":
		offset = free
	case "space-between":
		if len(children) > 1 {
			gap += free / float64(len(children)-1)
		}
	case "space-around":
		if len(children) > 0 {
			gap += free / float64(len(children))
			offset = free / float64(len(children)) / 2
		}
	}
	return offset, gap
}

func (m measurePass) placeOutOfFlow(n *widgets.Node, inner, childClip, viewport core.Rect) {
	for _, c := range n.Children {
		if widgets.Flag(c, "hidden") || widgets.HasAnchor(c) {
			continue
		}
		if widgets.IsPortalNode(c) {
			m.placeAbsoluteInRect(c, viewport, viewport, viewport)
			continue
		}
		if widgets.Str(c, "position", "") != "absolute" {
			continue
		}
		m.placeAbsoluteInRect(c, inner, childClip, viewport)
	}
}
