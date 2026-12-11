package widgets

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

const diffAutoSplitWidth = 72

type diffViewportLayout struct {
	width, numberWidth int
	split, wrap        bool
}

type viewportDiff struct {
	layout   diffViewportLayout
	rows     []diffViewportRow
	lineRows []uint32
	extentX  int
}

type diffViewportRow struct {
	left, right diffRowSpan
	split       bool
}

type diffRowSpan struct {
	line       int32
	start, end uint32
}

func (s diffRowSpan) row() ViewportRow {
	return ViewportRow{Line: int(s.line), Span: text.EditorRow{Start: int(s.start), End: int(s.end)}}
}

func DiffViewportMode(n *Node) (string, bool) {
	if n.Type != "viewport" {
		return "", false
	}
	mode, ok := n.Props["diff_mode"].(string)
	return mode, ok
}

func IsFormattedViewport(n *Node) bool {
	if _, diff := DiffViewportMode(n); diff {
		return true
	}
	_, code := CodeLanguage(n)
	return code
}

func projectDiffViewport(n *Node, old *ViewportProjection, measured viewportMeasure, width int) *ViewportProjection {
	mode, _ := DiffViewportMode(n)
	doc := measured.format.diff
	layout := diffViewportLayout{width: width, wrap: Flag(n, "soft_wrap")}
	if Flag(n, "show_line_numbers") && doc.MaxNumber > 0 {
		layout.numberWidth = decimalDigits(doc.MaxNumber) + 1
	}
	threshold := diffAutoSplitWidth
	if mode == "side_by_side" {
		threshold = 24
	}
	layout.split = mode != "unified" && width >= max(threshold, 2*(layout.numberWidth+1)+1)
	if !layout.split && width <= 2*layout.numberWidth {
		layout.numberWidth = 0
	}
	if old != nil && old.format == measured.format && old.diff != nil && old.diff.layout == layout {
		return old
	}
	diff := &viewportDiff{
		layout:   layout,
		rows:     make([]diffViewportRow, 0, len(doc.Lines)),
		lineRows: make([]uint32, len(doc.Lines)),
	}
	p := &ViewportProjection{doc: measured.doc, format: measured.format, diff: diff}
	bodyWidth := width
	if !layout.split {
		p.Gutter = 2 * layout.numberWidth
		bodyWidth -= p.Gutter
	}
	p.buildDiffRows(doc, bodyWidth)
	return p
}

func (p *ViewportProjection) buildDiffRows(doc *text.DiffDocument, width int) {
	d := p.diff
	leftPane, rightPane := p.DiffPanes(core.Rect{W: width})
	var leftRows, rightRows []ViewportRow
	var scratch []text.EditorRow
	lineSpans := func(dst []ViewportRow, line, usable int) []ViewportRow {
		if line < 0 {
			return dst[:0]
		}
		l := p.doc.lines[line]
		wrap := 0
		if d.layout.wrap {
			wrap = max(1, usable)
		} else {
			d.extentX = max(d.extentX, width+max(0, l.width()-usable))
		}
		return appendViewportRows(dst[:0], l, line, wrap, &scratch)
	}
	appendRow := func(left, right int, split bool) {
		if left >= 0 {
			d.lineRows[left] = uint32(len(d.rows)) + 1
		}
		if right >= 0 && right != left {
			d.lineRows[right] = uint32(len(d.rows)) + 1
		}
		leftWidth := width
		if split {
			leftWidth = leftPane.W - d.layout.numberWidth
		}
		leftRows = lineSpans(leftRows, left, leftWidth)
		rightRows = lineSpans(rightRows, right, rightPane.W-d.layout.numberWidth)
		for i := range max(len(leftRows), len(rightRows)) {
			d.rows = append(d.rows, diffViewportRow{diffPaneRow(leftRows, i), diffPaneRow(rightRows, i), split})
		}
	}
	for i := 0; i < len(doc.Lines); {
		line := doc.Lines[i]
		switch {
		case line.Hidden:
			i++
		case !d.layout.split || line.Old == 0 && line.New == 0:
			appendRow(i, -1, false)
			i++
		case line.Kind == text.SyntaxDiffContext:
			appendRow(i, i, true)
			i++
		default:
			removed, end := doc.ChangeRun(i)
			for j := range max(removed-i, end-removed) {
				left, right := -1, -1
				if i+j < removed {
					left = i + j
				}
				if removed+j < end {
					right = removed + j
				}
				appendRow(left, right, true)
			}
			i = end
		}
	}
}

func diffPaneRow(rows []ViewportRow, i int) diffRowSpan {
	if i >= len(rows) {
		return diffRowSpan{line: -1}
	}
	r := rows[i]
	return diffRowSpan{int32(r.Line), uint32(r.Span.Start), uint32(r.Span.End)}
}

func (p *ViewportProjection) DiffPanes(body core.Rect) (core.Rect, core.Rect) {
	left, right := body, body
	left.W = max(0, (body.W-1)/2)
	right.X += left.W + 1
	right.W = max(0, body.W-left.W-1)
	return left, right
}

func (p *ViewportProjection) DiffRow(index int) (left, right ViewportRow, split bool) {
	if p.diff == nil {
		return p.Row(index), ViewportRow{Line: -1}, false
	}
	row := p.diff.rows[index]
	return row.left.row(), row.right.row(), row.split
}

func (p *ViewportProjection) DiffInfo(line int) (text.DiffLine, int, bool) {
	if p.diff == nil || line < 0 {
		return text.DiffLine{}, 0, false
	}
	return p.format.diff.Lines[line], p.diff.layout.numberWidth, true
}

func (p *ViewportProjection) diffRowAt(line int) int {
	for i := min(line, len(p.diff.lineRows)-1); i >= 0; i-- {
		if row := p.diff.lineRows[i]; row != 0 {
			return int(row) - 1
		}
	}
	return 0
}
