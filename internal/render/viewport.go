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
	gutter := widgets.ViewportArea(n)
	gutter.W = min(gutter.W, p.Gutter)
	gutterClip := clip.Intersect(gutter)
	v := viewportPainter{cb: cb, p: p, clip: clip, cap: cap, scrollX: st.ScrollX,
		style: style, spanStyle: style, decor: viewportHighlights(n)}
	if len(v.decor.lines) != 0 {
		v.lineBG = terminal.ResolveColor(core.ResolveThemeTokens(ctx.Theme).SurfaceBackground, cap)
	}
	_, _, diff := p.DiffInfo(0)
	v.hasSyntax = p.HasSyntax()
	if !diff {
		v.doc, _ = widgets.RichViewportDocument(n)
	}
	v.hasStyles = v.doc.HasStyles() || v.hasSyntax
	if v.hasSyntax || diff {
		v.palette = text.NewSyntaxPalette(ctx.Theme)
	}
	if !ctx.Selection.Empty() && ctx.ValidTextSelection(n) {
		v.selection = ctx.Selection.Range
		v.selectedStyle = resolveSelectionStyle(style, ctx.Theme, cap)
		v.start, v.end = v.selection.Normalized()
	}
	for y := max(clip.Y, body.Y); y < min(clip.Y+clip.H, body.Y+body.H) && st.Scroll+y-body.Y < p.Len(); y++ {
		index := st.Scroll + y - body.Y
		if diff {
			v.paintDiff(index, y, body, gutterClip, gutter.X)
			continue
		}
		row := p.Row(index)
		if row.Span.Start == 0 && gutterClip.W > 0 {
			paintLineNumber(cb, gutter.X, y, p.Gutter, row.Line+1, style.Dim(true), gutterClip)
		}
		v.paintRow(row, y, body, style)
	}
}

type viewportPainter struct {
	cb                   *CellBuffer
	p                    *widgets.ViewportProjection
	clip                 core.Rect
	cap                  terminal.CapabilityProfile
	scrollX, spanEnd     int
	style, spanStyle     tcell.Style
	decor                viewportDecoration
	lineBG               tcell.Color
	doc                  core.StyledDocument
	palette              text.SyntaxPalette
	hasStyles, hasSyntax bool
	selection            core.TextRange
	start, end           core.TextPos
	selectedStyle        tcell.Style
}

func (v *viewportPainter) paintDiff(index, y int, body, gutterClip core.Rect, gutterX int) {
	if folded := v.p.DiffFoldLabel(index); folded != "" {
		terminal.Put(v.cb, body.X, y, folded, v.style.Dim(true), v.clip.Intersect(body))
		return
	}
	left, right, split := v.p.DiffRow(index)
	if split {
		a, b := v.p.DiffPanes(body)
		v.paintDiffPane(left, y, a, true)
		v.paintDiffPane(right, y, b, false)
		if x := a.X + a.W; x >= v.clip.X && x < v.clip.X+v.clip.W {
			v.cb.PutCellWidth(x, y, '|', "", 1, v.style.Dim(true))
		}
		return
	}
	info, numberWidth, _ := v.p.DiffInfo(left.Line)
	if left.Span.Start == 0 && gutterClip.W > 0 {
		v.paintDiffNumber(gutterX, y, numberWidth, int(info.Old), gutterClip)
		v.paintDiffNumber(gutterX+numberWidth, y, numberWidth, int(info.New), gutterClip)
	}
	v.paintRow(left, y, body, terminal.ApplyStyle(v.style, v.palette[info.Kind], v.cap))
}

func (v *viewportPainter) paintDiffPane(row widgets.ViewportRow, y int, pane core.Rect, old bool) {
	info, numberWidth, ok := v.p.DiffInfo(row.Line)
	if !ok {
		return
	}
	if row.Span.Start == 0 {
		number := info.New
		if old {
			number = info.Old
		}
		v.paintDiffNumber(pane.X, y, numberWidth, int(number), v.clip.Intersect(pane))
	}
	pane.X += numberWidth
	pane.W -= numberWidth
	v.paintRow(row, y, pane, terminal.ApplyStyle(v.style, v.palette[info.Kind], v.cap))
}

func (v *viewportPainter) paintDiffNumber(x, y, width, number int, clip core.Rect) {
	if width > 0 && number > 0 {
		paintLineNumber(v.cb, x, y, width, number, v.style.Dim(true), clip)
	}
}

func (v *viewportPainter) paintRow(row widgets.ViewportRow, y int, body core.Rect, base tcell.Style) {
	clip := v.clip.Intersect(body)
	if clip.W == 0 {
		return
	}
	lineIndex := sort.SearchInts(v.decor.lines, row.Line+1)
	accent := lineIndex < len(v.decor.lines) && v.decor.lines[lineIndex] == row.Line+1
	rowStyle := base
	if accent {
		rowStyle = viewportLineStyle(rowStyle, v.lineBG, v.cap)
		v.cb.FillRect(core.Rect{X: clip.X, Y: y, W: clip.W, H: 1}, rowStyle)
	}
	left := clip.X - body.X + v.scrollX
	first, last := v.p.VisibleColumns(row, left, left+clip.W)
	index := v.p.GlyphIndex(row, first)
	highlights := v.decor.highlights
	highlight := sort.Search(len(highlights), func(i int) bool { return highlights[i].end > index })
	inSelection := !v.selection.Empty() && row.Line >= v.start.Line && row.Line <= v.end.Line
	changes := v.p.DiffSpans(row.Line)
	x := body.X + v.p.Column(row, first) - v.scrollX
	if ascii, ok := v.p.ASCII(row); ok && !v.hasStyles && !inSelection && len(changes) == 0 && (highlight == len(highlights) || highlights[highlight].start >= index+last-first) {
		terminal.Put(v.cb, x, y, ascii[first-row.Span.Start:last-row.Span.Start], rowStyle, clip)
		return
	}
	for i := first; i < last; i, index = i+1, index+1 {
		glyph, w, offset := v.p.Glyph(row, i)
		cellX := x
		x += w
		tab := v.p.ExpandsTabs() && glyph == "\t"
		if w == 0 || !tab && (cellX < clip.X || x > clip.X+clip.W) {
			continue
		}
		cellStyle := rowStyle
		if v.hasStyles {
			if offset >= v.spanEnd {
				v.advanceSpan(offset)
			}
			cellStyle = v.spanStyle
			if accent {
				cellStyle = viewportLineStyle(cellStyle, v.lineBG, v.cap)
			}
		}
		for highlight < len(highlights) && highlights[highlight].end <= index {
			highlight++
		}
		if highlight < len(highlights) && highlights[highlight].start <= index {
			cellStyle = cellStyle.Reverse(true)
		}
		for len(changes) != 0 && changes[0].End <= uint32(offset) {
			changes = changes[1:]
		}
		if len(changes) != 0 && changes[0].Start < uint32(offset+len(glyph)) {
			cellStyle = cellStyle.Bold(true).Underline(true)
		}
		if inSelection && v.selection.Contains(core.TextPos{Line: row.Line, Col: i}) {
			cellStyle = v.selectedStyle
		}
		if tab {
			v.cb.FillRect((core.Rect{X: cellX, Y: y, W: w, H: 1}).Intersect(clip), cellStyle)
			continue
		}
		firstRune, bytes := utf8.DecodeRuneInString(glyph)
		v.cb.PutCellWidth(cellX, y, firstRune, glyph[bytes:], w, cellStyle)
	}
}

func (v *viewportPainter) advanceSpan(offset int) {
	var rendition core.Style
	if v.hasSyntax {
		kind, end := v.p.SyntaxAt(offset)
		rendition, v.spanEnd = v.palette[kind], end
	} else {
		rendition, v.spanEnd = v.doc.SpanAt(offset)
	}
	v.spanStyle = terminal.ApplyStyle(v.style, rendition, v.cap)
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
