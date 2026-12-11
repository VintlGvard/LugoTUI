package widgets

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
)

func (p *ViewportProjection) ASCII(row ViewportRow) (string, bool) {
	line := p.line(row.Line)
	if line.shaped != nil {
		return "", false
	}
	return p.slice(line.start+row.Span.Start, line.start+row.Span.End), true
}

func (p *ViewportProjection) Glyph(row ViewportRow, i int) (glyph string, width, offset int) {
	line := p.line(row.Line)
	if line.shaped != nil {
		from, to := line.shaped.Offset(i), line.shaped.Offset(i+1)
		return p.slice(line.start+from, line.start+to), line.shaped.Column(i, i+1), line.start + from
	}
	return p.slice(line.start+i, line.start+i+1), 1, line.start + i
}

func (p *ViewportProjection) GlyphIndex(row ViewportRow, i int) int {
	return p.line(row.Line).first + i
}

func (p *ViewportProjection) Column(row ViewportRow, i int) int {
	line := p.line(row.Line)
	if line.shaped != nil {
		return line.shaped.Column(row.Span.Start, i)
	}
	return i - row.Span.Start
}

func (p *ViewportProjection) VisibleColumns(row ViewportRow, left, right int) (int, int) {
	line := p.line(row.Line)
	if line.shaped != nil {
		return line.shaped.VisibleColumns(row.Span, left, right)
	}
	return row.Span.Start + min(row.Span.End-row.Span.Start, max(0, left)),
		row.Span.Start + min(row.Span.End-row.Span.Start, max(0, right))
}

func (p *ViewportProjection) PositionAt(body core.Rect, st *state.WidgetState, x, y int) core.TextPos {
	index := st.Scroll + min(body.H-1, max(0, y-body.Y))
	if index >= p.Len() {
		last := p.Row(p.Len() - 1)
		return core.TextPos{Line: last.Line, Col: last.Span.End}
	}
	row, right, split := p.DiffRow(max(0, index))
	if split {
		leftPane, rightPane := p.DiffPanes(body)
		pane := leftPane
		if right.Line >= 0 && (row.Line < 0 || x >= rightPane.X) {
			row, pane = right, rightPane
		}
		numbers := min(pane.W, p.diff.layout.numberWidth)
		pane.X += numbers
		pane.W -= numbers
		body = pane
	}
	column := max(0, min(body.W, x-body.X)) + st.ScrollX
	line := p.line(row.Line)
	if line.shaped != nil {
		return core.TextPos{Line: row.Line, Col: line.shaped.ClusterAt(row.Span, column)}
	}
	return core.TextPos{Line: row.Line, Col: min(row.Span.End, row.Span.Start+column)}
}

func (p *ViewportProjection) CopyText(r core.TextRange) string {
	start, end := r.Normalized()
	from, to := p.byteOffset(start), p.byteOffset(end)
	if to <= from {
		return ""
	}
	if p.format != nil {
		return p.slice(from, to)
	}
	return strings.ReplaceAll(p.slice(from, to), "\r\n", "\n")
}

func (p *ViewportProjection) byteOffset(pos core.TextPos) int {
	count := 0
	if p.blocks != nil {
		count = p.blocks.lines
	} else {
		count = len(p.doc.lines)
	}
	line := p.line(min(count-1, max(0, pos.Line)))
	col := min(line.count(), max(0, pos.Col))
	if line.shaped == nil {
		return line.start + col
	}
	return line.start + line.shaped.Offset(col)
}

func (p *ViewportProjection) line(index int) viewportHardLine {
	if p.blocks != nil {
		return p.blocks.line(index)
	}
	return p.doc.lines[index]
}

func (p *ViewportProjection) slice(start, end int) string {
	if p.blocks != nil {
		return p.blocks.doc.TextRange(start, end)
	}
	return p.doc.source[start:end]
}
