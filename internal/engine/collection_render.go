package engine

import (
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/gdamore/tcell/v2"
)

type viewportLine = collections.ViewportLine

func cachedViewportLines(c *collectionState, text string, width int, wrap bool) []viewportLine {
	return collections.CachedViewportLines(c, text, width, wrap)
}

func viewportLines(text string, width int, wrap bool) []viewportLine {
	return collections.ViewportLines(text, width, wrap)
}

func (r *Runtime) paintCollection(screen tcell.Screen, n *Node, st tcell.Style, cr, clip Rect) bool {
	return collections.Paint(r.widgetContext(), screen, n, st, cr, clip)
}
