package layout

import (
	"strconv"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func Insets(n *widgets.Node) core.Sides {
	return widgets.PropSides(n, "padding").Add(widgets.NodeBorderSides(n).Insets())
}

func ContentRect(n *widgets.Node) core.Rect {
	return widgets.ContentRect(n)
}

func SizeProp(n *widgets.Node, key string, parent int, fallback float64) float64 {
	if f, ok := core.FloatVal(n.Props[key]); ok {
		return f
	}
	if v, ok := n.Props[key].(string); ok && strings.HasSuffix(v, "%") {
		f, _ := strconv.ParseFloat(strings.TrimSuffix(v, "%"), 64)
		return float64(parent) * f / 100
	}
	return fallback
}

func Bounded(n *widgets.Node, key string, v float64, parent int) float64 {
	return max(SizeProp(n, "min_"+key, parent, 0), min(SizeProp(n, "max_"+key, parent, 1e6), v))
}
