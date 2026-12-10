package layout

import (
	"strconv"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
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
	if v, ok := n.Props[key].(string); parent >= 0 && ok && strings.HasSuffix(v, "%") {
		f, _ := strconv.ParseFloat(strings.TrimSuffix(v, "%"), 64)
		return float64(parent) * f / 100
	}
	return fallback
}

func Bounded(n *widgets.Node, key string, v float64, parent int) float64 {
	return max(SizeProp(n, "min_"+key, parent, 0), min(SizeProp(n, "max_"+key, parent, 1e6), v))
}

func autoSize(n *widgets.Node, axis string) bool {
	v, ok := n.Props[axis]
	return !ok || v == "auto"
}

func axisSides(sides core.Sides, horizontal bool) (int, int) {
	if horizontal {
		return sides.Left, sides.Right
	}
	return sides.Top, sides.Bottom
}

func wrapsFlex(n *widgets.Node) bool {
	return (n.Type == "row" || n.Type == "column" || n.Type == "box") && widgets.Flag(n, "flex_wrap")
}

func usesTrackLayout(n *widgets.Node) bool {
	return n.Type == "grid" || wrapsFlex(n)
}

func autoHeightEditor(n *widgets.Node) bool {
	return (n.Type == "input" || n.Type == "textarea") && editors.VisualRows(n) && widgets.Flag(n, "auto_height") && autoSize(n, "height")
}

func widthDependentLayout(n *widgets.Node) bool {
	if usesTrackLayout(n) || autoHeightEditor(n) {
		return true
	}
	for _, child := range n.Children {
		if widthDependentLayout(child) {
			return true
		}
	}
	return false
}

func childAlign(parent, child *widgets.Node) string {
	return widgets.Str(child, "align_self", widgets.Str(parent, "align", "stretch"))
}

func flexCrossSize(n *widgets.Node, axis string, cross, margins int, natural float64, align string) float64 {
	if _, ok := n.Props[axis]; align == "stretch" && (!ok || usesTrackLayout(n) && autoSize(n, axis)) {
		natural = float64(max(0, cross-margins))
	}
	return Bounded(n, axis, SizeProp(n, axis, cross, natural), cross)
}

func trackChildren(n *widgets.Node) []*widgets.Node {
	var children []*widgets.Node
	for _, child := range n.Children {
		if !widgets.Flag(child, "hidden") && !widgets.HasAnchor(child) && !widgets.IsPortalNode(child) && widgets.Str(child, "position", "") != "absolute" {
			children = append(children, child)
		}
	}
	return children
}
