package engine

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type Rect = core.Rect

func intersect(a, b Rect) Rect { return a.Intersect(b) }

func size(n *Node, key string, parent int, fallback float64) float64 {
	return layout.SizeProp(n, key, parent, fallback)
}

func bounded(n *Node, key string, v float64, parent int) float64 {
	return layout.Bounded(n, key, v, parent)
}

func nodeInsets(n *Node) core.Sides { return layout.Insets(n) }

func buttonAffixes(n *Node) (string, string) { return widgets.ButtonAffixes(n) }

func Layout(root *Node, w, h int) error { return layout.Layout(root, w, h) }

func place(n *Node, r, clip Rect) { layout.Place(n, r, clip) }

func measureText(n *Node) string { return layout.MeasureText(n) }

func invalidateMeasure(n *Node) { layout.InvalidateMeasure(n) }

func measuredHeight(n *Node, width int) float64 { return layout.MeasuredHeight(n, width) }
