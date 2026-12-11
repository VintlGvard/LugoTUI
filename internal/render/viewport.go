package render

import (
	"sort"
	"strconv"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type viewportHighlight struct{ start, end int }

type viewportDecoration struct {
	highlights []viewportHighlight
	lines      []int
}

func viewportHighlights(n *widgets.Node) viewportDecoration {
	if n.Cache.LinesCacheValid {
		decor, _ := n.Cache.LinesCacheData.(viewportDecoration)
		return decor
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
	entries, _ = n.Props["highlight_lines"].([]any)
	var lines []int
	for _, raw := range entries {
		if line, ok := core.FloatVal(raw); ok {
			lines = append(lines, int(line))
		}
	}
	sort.Ints(lines)
	decor := viewportDecoration{merged, lines}
	n.Cache.LinesCacheData, n.Cache.LinesCacheValid = decor, true
	return decor
}

func paintViewport(ctx *widgets.Context, cb *CellBuffer, n *widgets.Node, st *state.WidgetState, style tcell.Style, clip core.Rect, cap terminal.CapabilityProfile) {
	p := widgets.CachedViewport(st)
	if p == nil {
		return
	}
	if header, show := widgets.ViewportHeader(n); show {
		rect := widgets.ContentRect(n)
		terminal.Put(cb, rect.X, rect.Y, header, style.Bold(true), clip)
	}
	body := widgets.ViewportBody(n, p)
	textClip := clip.Intersect(body)
	gutter := widgets.ViewportArea(n)
	gutter.W = min(gutter.W, p.Gutter)
	gutterClip := clip.Intersect(gutter)
	decor := viewportHighlights(n)
	highlights := decor.highlights
	lineBG := tcell.ColorDefault
	if len(decor.lines) != 0 {
		lineBG = terminal.ResolveColor(core.ResolveThemeTokens(ctx.Theme).SurfaceBackground, cap)
	}
	doc, _ := widgets.RichViewportDocument(n)
	hasSyntax := p.HasSyntax()
	hasStyles := doc.HasStyles() || hasSyntax
	var palette text.SyntaxPalette
	if hasSyntax {
		palette = text.NewSyntaxPalette(ctx.Theme)
	}
	spanStyle, spanEnd := style, 0
	var selection core.TextRange
	var selectedStyle tcell.Style
	if !ctx.Selection.Empty() && ctx.ValidTextSelection(n) {
		selection = ctx.Selection.Range
		selectedStyle = resolveSelectionStyle(style, ctx.Theme, cap)
	}
	start, end := selection.Normalized()
	for y := max(clip.Y, body.Y); y < clip.Y+clip.H && st.Scroll+y-body.Y < p.Len(); y++ {
		row := p.Row(st.Scroll + y - body.Y)
		if row.Span.Start == 0 && gutterClip.W > 0 {
			paintLineNumber(cb, gutter.X, y, p.Gutter, row.Line+1, style.Dim(true), gutterClip)
		}
		if textClip.W == 0 {
			continue
		}
		lineIndex := sort.SearchInts(decor.lines, row.Line+1)
		accent := lineIndex < len(decor.lines) && decor.lines[lineIndex] == row.Line+1
		rowStyle := style
		if accent {
			rowStyle = viewportLineStyle(style, lineBG, cap)
			cb.FillRect(core.Rect{X: textClip.X, Y: y, W: textClip.W, H: 1}, rowStyle)
		}
		left := textClip.X - body.X + st.ScrollX
		first, last := p.VisibleColumns(row, left, left+textClip.W)
		index := p.GlyphIndex(row, first)
		highlight := sort.Search(len(highlights), func(i int) bool { return highlights[i].end > index })
		inSelection := !selection.Empty() && row.Line >= start.Line && row.Line <= end.Line
		x := body.X + p.Column(row, first) - st.ScrollX
		if ascii, ok := p.ASCII(row); ok && !hasStyles && !inSelection && (highlight == len(highlights) || highlights[highlight].start >= index+last-first) {
			terminal.Put(cb, x, y, ascii[first-row.Span.Start:last-row.Span.Start], rowStyle, textClip)
			continue
		}
		for i := first; i < last; i, index = i+1, index+1 {
			glyph, w, offset := p.Glyph(row, i)
			cellX := x
			x += w
			tab := p.ExpandsTabs() && glyph == "\t"
			if w == 0 || !tab && (cellX < textClip.X || x > textClip.X+textClip.W) {
				continue
			}
			if hasStyles && offset >= spanEnd {
				var rendition core.Style
				if hasSyntax {
					kind, end := p.SyntaxAt(offset)
					rendition, spanEnd = palette[kind], end
				} else {
					rendition, spanEnd = doc.SpanAt(offset)
				}
				spanStyle = terminal.ApplyStyle(style, rendition, cap)
			}
			cellStyle := spanStyle
			if accent {
				cellStyle = viewportLineStyle(cellStyle, lineBG, cap)
			}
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

func viewportLineStyle(style tcell.Style, background tcell.Color, cap terminal.CapabilityProfile) tcell.Style {
	if cap.NoColor {
		return style.Reverse(true)
	}
	return style.Background(background)
}

func paintLineNumber(cb *CellBuffer, x, y, width, number int, style tcell.Style, clip core.Rect) {
	var buffer [24]byte
	digits := strconv.AppendInt(buffer[:0], int64(number), 10)
	padding := max(0, width-1-len(digits))
	copy(buffer[padding:], digits)
	for i := range padding {
		buffer[i] = ' '
	}
	end := padding + len(digits)
	buffer[end] = ' '
	if y < clip.Y || y >= clip.Y+clip.H {
		return
	}
	for i := max(0, clip.X-x); i < min(end+1, clip.X+clip.W-x); i++ {
		cb.PutCellWidth(x+i, y, rune(buffer[i]), "", 1, style)
	}
}
