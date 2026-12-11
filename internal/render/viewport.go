package render

import (
	"fmt"
	"sort"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type viewportHighlight struct{ start, end int }

func viewportHighlights(n *widgets.Node) []viewportHighlight {
	if n.Cache.LinesCacheValid {
		ranges, _ := n.Cache.LinesCacheData.([]viewportHighlight)
		return ranges
	}
	entries, _ := n.Props["highlights"].([]any)
	var ranges []viewportHighlight
	for _, raw := range entries {
		m, _ := raw.(map[string]any)
		start, ok := core.FloatVal(m["start"])
		end, okEnd := core.FloatVal(m["end"])
		if ok && okEnd {
			ranges = append(ranges, viewportHighlight{int(start) - 1, int(end)})
		}
	}
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].start < ranges[j].start })
	merged := ranges[:0]
	for _, span := range ranges {
		if last := len(merged) - 1; last >= 0 && span.start <= merged[last].end {
			merged[last].end = max(merged[last].end, span.end)
		} else {
			merged = append(merged, span)
		}
	}
	n.Cache.LinesCacheData, n.Cache.LinesCacheValid = merged, true
	return merged
}

func paintViewport(ctx *widgets.Context, cb *CellBuffer, n *widgets.Node, st *state.WidgetState, style tcell.Style, clip core.Rect, cap terminal.CapabilityProfile) {
	p := widgets.CachedViewport(st)
	if p == nil {
		return
	}
	body := widgets.ViewportBody(n, p)
	textClip := clip.Intersect(body)
	gutter := widgets.ChildViewport(n)
	gutter.W = min(gutter.W, p.Gutter)
	gutterClip := clip.Intersect(gutter)
	highlights := viewportHighlights(n)
	doc, rich := widgets.RichViewportDocument(n)
	hasStyles := doc.HasStyles()
	spanStyle, spanEnd := style, 0
	var selection core.TextRange
	var selectedStyle tcell.Style
	if !ctx.Selection.Empty() && ctx.ValidTextSelection(n) {
		selection = ctx.Selection.Range
		selectedStyle = resolveSelectionStyle(style, ctx.Theme, cap)
	}
	start, end := selection.Normalized()
	for y := clip.Y; y < clip.Y+clip.H && st.Scroll+y-body.Y < p.Len(); y++ {
		row := p.Row(st.Scroll + y - body.Y)
		if row.Span.Start == 0 && gutterClip.W > 0 {
			terminal.Put(cb, gutter.X, y, fmt.Sprintf("%*d ", p.Gutter-1, row.Line+1), style.Dim(true), gutterClip)
		}
		if textClip.W == 0 {
			continue
		}
		left := textClip.X - body.X + st.ScrollX
		first, last := p.VisibleColumns(row, left, left+textClip.W)
		index := p.GlyphIndex(row, first)
		highlight := sort.Search(len(highlights), func(i int) bool { return highlights[i].end > index })
		inSelection := !selection.Empty() && row.Line >= start.Line && row.Line <= end.Line
		x := body.X + p.Column(row, first) - st.ScrollX
		if ascii, ok := p.ASCII(row); ok && !hasStyles && !inSelection && (highlight == len(highlights) || highlights[highlight].start >= index+last-first) {
			terminal.Put(cb, x, y, ascii[first-row.Span.Start:last-row.Span.Start], style, textClip)
			continue
		}
		for i := first; i < last; i, index = i+1, index+1 {
			glyph, w, offset := p.Glyph(row, i)
			cellX := x
			x += w
			tab := rich && glyph == "\t"
			if w == 0 || !tab && (cellX < textClip.X || x > textClip.X+textClip.W) {
				continue
			}
			if hasStyles && offset >= spanEnd {
				var rendition core.Style
				rendition, spanEnd = doc.SpanAt(offset)
				spanStyle = terminal.ApplyStyle(style, rendition, cap)
			}
			cellStyle := spanStyle
			for highlight < len(highlights) && highlights[highlight].end <= index {
				highlight++
			}
			if highlight < len(highlights) && highlights[highlight].start <= index {
				cellStyle = cellStyle.Reverse(true)
			}
			if inSelection && selection.Contains(core.TextPos{Line: row.Line, Col: i}) {
				cellStyle = selectedStyle
			}
			if tab {
				cb.FillRect((core.Rect{X: cellX, Y: y, W: w, H: 1}).Intersect(textClip), cellStyle)
				continue
			}
			firstRune, bytes := utf8.DecodeRuneInString(glyph)
			cb.PutCellWidth(cellX, y, firstRune, glyph[bytes:], w, cellStyle)
		}
	}
}
