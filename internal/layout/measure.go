package layout

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
)

func PlainText(n *widgets.Node) string {
	if spans, ok := n.Props["spans"].([]any); ok {
		var b strings.Builder
		for _, v := range spans {
			m, _ := v.(map[string]any)
			s, _ := m["text"].(string)
			b.WriteString(s)
		}
		return b.String()
	}
	return widgets.Str(n, "text", widgets.Str(n, "title", ""))
}

func MeasureText(n *widgets.Node) string {
	txt := PlainText(n)
	if n.Cache.LayoutBound {
		if _, spans := n.Props["spans"].([]any); !spans {
			txt = n.Cache.LayoutText
		}
	}
	if n.Type == "button" {
		prefix, suffix := widgets.ButtonAffixes(n)
		return prefix + txt + suffix
	}
	return txt
}

func Intrinsic(n *widgets.Node) (float64, float64) {
	if n.Cache.IntrinsicValid {
		return n.Cache.IntrinsicCache[0], n.Cache.IntrinsicCache[1]
	}
	if widgets.Flag(n, "hidden") {
		return 0, 0
	}
	insets := Insets(n)
	txt := MeasureText(n)
	if primitive := primitives.Text(n); primitive != "" {
		txt = primitive
	}
	w, h := 0, 0
	for line := range strings.SplitSeq(txt, "\n") {
		w = max(w, text.TextWidth(line))
		h++
	}
	switch n.Type {
	case "input", "button":
		h = 1
	case "textarea", "list", "scroll", "table", "viewport", "tree", "filepicker":
		h = 3
	}
	if len(n.Children) > 0 {
		w, h = 0, 0
		row := widgets.Str(n, "direction", n.Type) == "row"
		count := 0
		for _, c := range n.Children {
			if widgets.Flag(c, "hidden") || widgets.Str(c, "position", "") == "absolute" {
				continue
			}
			cw, ch := Intrinsic(c)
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
	n.Cache.IntrinsicCache = [2]float64{float64(w + insets.Horizontal()), float64(h + insets.Vertical())}
	n.Cache.IntrinsicValid = true
	return n.Cache.IntrinsicCache[0], n.Cache.IntrinsicCache[1]
}

func MeasuredHeight(n *widgets.Node, width int) (heightResult float64) {
	if n.Cache.MeasuredValid && n.Cache.MeasuredWidth == width {
		return n.Cache.MeasuredHeightCache
	}
	defer func() {
		n.Cache.MeasuredValid = true
		n.Cache.MeasuredWidth = width
		n.Cache.MeasuredHeightCache = heightResult
	}()
	_, h := Intrinsic(n)
	if widgets.Flag(n, "hidden") {
		return 0
	}
	insets := Insets(n)
	inner := max(0, width-insets.Horizontal())
	if n.Type == "text" && widgets.Str(n, "wrap", "") != "none" && inner > 0 {
		return float64(len(text.Lines(MeasureText(n), inner, true)) + insets.Vertical())
	}
	if len(n.Children) == 0 {
		return h
	}
	row := widgets.Str(n, "direction", n.Type) == "row"
	availAutoW := inner
	if row {
		flowCount := 0
		fixedW := 0
		autoCount := 0
		for _, c := range n.Children {
			if widgets.Flag(c, "hidden") || widgets.Str(c, "position", "") == "absolute" {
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
		if widgets.Flag(c, "hidden") || widgets.Str(c, "position", "") == "absolute" {
			continue
		}
		cm := widgets.PropSides(c, "margin")
		defW := float64(inner - cm.Horizontal())
		if row {
			defW = float64(availAutoW - cm.Horizontal())
		}
		cw := SizeProp(c, "width", inner, defW)
		ch := SizeProp(c, "height", 0, MeasuredHeight(c, max(0, int(cw))))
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
