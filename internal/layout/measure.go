package layout

import (
	"math"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
)

func measureText(n *widgets.Node, def widgets.Definition) string {
	txt := widgets.PlainText(n)
	if n.Cache.LayoutBound {
		if _, spans := n.Props["spans"].([]any); !spans {
			txt = n.Cache.LayoutText
		}
	}
	if def.MeasureLabel != nil {
		return def.MeasureLabel(n, txt)
	}
	return txt
}

func Intrinsic(n *widgets.Node) (float64, float64) {
	return (measurePass{}).intrinsic(n)
}

func (m measurePass) intrinsic(n *widgets.Node) (float64, float64) {
	if n.Cache.IntrinsicValid {
		return n.Cache.IntrinsicCache[0], n.Cache.IntrinsicCache[1]
	}
	size := m.measure(n, intrinsicWidth)
	n.Cache.IntrinsicCache = [2]float64{size.width, size.height}
	n.Cache.IntrinsicValid = true
	return size.width, size.height
}

func (m measurePass) measure(n *widgets.Node, width int) measuredSize {
	key, canCache := m.key(n, width)
	if canCache {
		if size, ok := m.cache.load(key); ok {
			return size
		}
	}
	var size measuredSize
	if width == intrinsicWidth {
		size.width, size.height = m.calculateIntrinsic(n)
	} else {
		size.height = m.calculateHeight(n, width)
	}
	if canCache {
		m.cache.store(key, size)
	}
	return size
}

func (m measurePass) calculateIntrinsic(n *widgets.Node) (float64, float64) {
	if widgets.Flag(n, "hidden") {
		return 0, 0
	}
	insets := Insets(n)
	if n.Type == "grid" {
		grid := m.measureGrid(n, trackChildren(n), -1, -1)
		return float64(grid.width + insets.Horizontal()), float64(grid.height + insets.Vertical())
	}
	if n.Type == "tabs" {
		w, h := m.measureTabs(n, intrinsicWidth)
		return w + float64(insets.Horizontal()), h + float64(insets.Vertical())
	}
	if n.Type == "split" && len(n.Children) == 2 {
		aw, ah := m.intrinsic(n.Children[0])
		bw, bh := m.intrinsic(n.Children[1])
		w, h := aw+bw+1, max(ah, bh)
		if widgets.Str(n, "axis", "") == "vertical" {
			w, h = max(aw, bw), ah+bh+1
		}
		return w + float64(insets.Horizontal()), h + float64(insets.Vertical())
	}
	def, _ := widgets.DefaultRegistry().Lookup(n.Type)
	if def.Measure != nil {
		w, h := def.Measure(n)
		return float64(w + insets.Horizontal()), float64(h + insets.Vertical())
	}
	txt := measureText(n, def)
	if primitive := primitives.Text(n); primitive != "" {
		txt = primitive
	}
	w, h := 0, 0
	if width, ok := widgets.MeasureStyledViewport(n, m.editors[n.ID]); ok {
		w = width
		if language, code := widgets.CodeLanguage(n); code {
			w = max(w, text.TextWidth(language))
		}
	} else if (n.Type == "input" || n.Type == "textarea") && widgets.IsSensitiveNode(n) {
		w, h = editors.MaskedSize(n, m.editors[n.ID], txt)
	} else {
		for line := range strings.SplitSeq(txt, "\n") {
			w = max(w, text.TextWidth(line))
			h++
		}
	}
	if autoHeightEditor(n) {
		w += editors.PrefixWidth(n, txt)
		h = int(Bounded(n, "height", float64(h+insets.Vertical()), -1)) - insets.Vertical()
	} else if def.SingleLine {
		h = 1
	} else {
		switch n.Type {
		case "textarea", "list", "scroll", "table", "viewport", "virtual_list", "tree", "filepicker":
			h = 3
		}
	}
	if len(n.Children) > 0 {
		w, h = 0, 0
		row := widgets.Str(n, "direction", n.Type) == "row"
		count := 0
		for _, c := range n.Children {
			if widgets.Flag(c, "hidden") || widgets.Str(c, "position", "") == "absolute" || widgets.IsPortalNode(c) {
				continue
			}
			cw, ch := m.intrinsic(c)
			cw = SizeProp(c, "width", 0, cw)
			ch = SizeProp(c, "height", 0, ch)
			cm := widgets.PropSides(c, "margin")
			if row {
				w += int(cw) + cm.Horizontal()
				h = max(h, int(ch)+cm.Vertical())
			} else {
				h += int(ch) + cm.Vertical()
				w = max(w, int(cw)+cm.Horizontal())
			}
			count++
		}
		if row {
			w += max(0, count-1) * int(widgets.Num(n, "gap", 0))
		} else {
			h += max(0, count-1) * int(widgets.Num(n, "gap", 0))
		}
	}
	return float64(w + insets.Horizontal()), float64(h + insets.Vertical())
}

func MeasuredHeight(n *widgets.Node, width int) float64 {
	return (measurePass{}).measuredHeight(n, width)
}

func (m measurePass) measuredHeight(n *widgets.Node, width int) float64 {
	width = max(0, width)
	if n.Cache.MeasuredValid && n.Cache.MeasuredWidth == width {
		return n.Cache.MeasuredHeightCache
	}
	height := m.measure(n, width).height
	n.Cache.MeasuredValid = true
	n.Cache.MeasuredWidth = width
	n.Cache.MeasuredHeightCache = height
	return height
}

func (m measurePass) calculateHeight(n *widgets.Node, width int) float64 {
	if widgets.Flag(n, "hidden") {
		return 0
	}
	insets := Insets(n)
	inner := max(0, width-insets.Horizontal())
	if n.Type == "grid" {
		grid := m.measureGrid(n, trackChildren(n), inner, -1)
		return float64(grid.height + insets.Vertical())
	}
	if n.Type == "tabs" {
		_, h := m.measureTabs(n, inner)
		return h + float64(insets.Vertical())
	}
	if wrapsFlex(n) {
		return m.wrapFlex(n, trackChildren(n), core.Rect{W: inner, H: -1}, nil) + float64(insets.Vertical())
	}
	_, h := m.intrinsic(n)
	def, _ := widgets.DefaultRegistry().Lookup(n.Type)
	if autoHeightEditor(n) {
		s := m.editors[n.ID]
		if s == nil {
			s = &state.WidgetState{Value: measureText(n, def)}
		}
		width := inner - editors.PrefixWidth(n, s.Value)
		lines := editors.Visual(n, s, width, true)
		return Bounded(n, "height", float64(len(lines.Rows)+insets.Vertical()), -1)
	}
	if def.WrapHeight && widgets.Str(n, "wrap", "") != "none" && inner > 0 {
		return float64(len(text.Lines(measureText(n, def), inner, true)) + insets.Vertical())
	}
	if len(n.Children) == 0 || def.Measure != nil || n.Type == "split" {
		return h
	}
	row := widgets.Str(n, "direction", n.Type) == "row"
	availAutoW := inner
	if row {
		flowCount := 0
		fixedW := 0
		autoCount := 0
		for _, c := range n.Children {
			if widgets.Flag(c, "hidden") || widgets.Str(c, "position", "") == "absolute" || widgets.IsPortalNode(c) {
				continue
			}
			flowCount++
			cm := widgets.PropSides(c, "margin")
			if _, hasW := c.Props["width"]; hasW {
				fixedW += int(SizeProp(c, "width", inner, 0)) + cm.Horizontal()
			} else {
				autoCount++
			}
		}
		if autoCount > 0 {
			totalGap := int(widgets.Num(n, "gap", 0)) * max(0, flowCount-1)
			availAutoW = max(1, (inner-totalGap-fixedW)/autoCount)
		}
	}
	height := 0.0
	count := 0
	for _, c := range n.Children {
		if widgets.Flag(c, "hidden") || widgets.Str(c, "position", "") == "absolute" || widgets.IsPortalNode(c) {
			continue
		}
		cm := widgets.PropSides(c, "margin")
		defW := float64(inner - cm.Horizontal())
		if row {
			defW = float64(availAutoW - cm.Horizontal())
		}
		cw := SizeProp(c, "width", inner, defW)
		if !row && widthDependentLayout(c) {
			iw, _ := m.intrinsic(c)
			cw = math.Round(flexCrossSize(c, "width", inner, cm.Horizontal(), iw, childAlign(n, c)))
		}
		ch := SizeProp(c, "height", 0, m.measuredHeight(c, max(0, int(cw))))
		if row {
			height = max(height, ch+float64(cm.Vertical()))
		} else {
			height += ch + float64(cm.Vertical())
		}
		count++
	}
	if !row {
		height += float64(max(0, count-1)) * widgets.Num(n, "gap", 0)
	}
	return height + float64(insets.Vertical())
}
