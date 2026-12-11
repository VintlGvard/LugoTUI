package text

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func WrapStyledLines(doc core.StyledDocument, width int) []core.StyledLine {
	var lines []core.StyledLine
	var spans []core.StyledSpan
	var rows []EditorRow
	var points []lineBoundary
	start := 0
	for line := range strings.SplitSeq(doc.PlainText(), "\n") {
		geometry := shapeLine(line, true, points)
		if geometry.points != nil {
			points = geometry.points
		}
		rows = geometry.Wrap(rows[:0], width)
		for _, row := range rows {
			begin := len(spans)
			spans = appendStyledRow(spans, doc, line, start, geometry, row)
			lines = append(lines, core.StyledLine{
				Spans: spans[begin:len(spans):len(spans)],
				Width: geometry.Column(row.Start, row.End),
			})
		}
		start += len(line) + 1
	}
	return lines
}

func appendStyledRow(dst []core.StyledSpan, doc core.StyledDocument, line string, start int, g LineGeometry, row EditorRow) []core.StyledSpan {
	from, end := g.Offset(row.Start), g.Offset(row.End)
	for from < end {
		style, until := doc.SpanAt(start + from)
		to := end
		if until-start < end {
			to = g.Offset(g.BoundaryAtOrAfter(until - start))
		}
		for from < to {
			tab := strings.IndexByte(line[from:to], '\t')
			if tab < 0 {
				dst = append(dst, core.StyledSpan{Text: line[from:to], Style: style})
				break
			}
			if tab > 0 {
				dst = append(dst, core.StyledSpan{Text: line[from : from+tab], Style: style})
			}
			from += tab
			i := g.BoundaryAtOrAfter(from)
			dst = append(dst, core.StyledSpan{Text: TabSpaces[:g.Column(i, i+1)], Style: style})
			from++
		}
		from = to
	}
	return dst
}
