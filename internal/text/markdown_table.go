package text

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/yuin/goldmark/ast"
	ext "github.com/yuin/goldmark/extension/ast"
)

func (r markdownRenderer) table(table *ext.Table, prefix string) {
	columns := len(table.Alignments)
	widths := make([]int, columns)
	rows := make([][]core.StyledDocument, 0, table.ChildCount())
	for row := table.FirstChild(); row != nil; row = row.NextSibling() {
		cells := r.tableCells(row, widths)
		rows = append(rows, cells)
	}
	if r.width > 0 {
		markdownFitColumns(widths, max(columns, r.width-TextWidth(prefix)-3*(columns-1)))
	}
	for i, cells := range rows {
		if i != 0 {
			r.out.append("\n"+prefix, core.Style{})
		}
		r.tableRow(cells, widths, table.Alignments, prefix)
	}
}

func (r markdownRenderer) tableCells(row ast.Node, widths []int) []core.StyledDocument {
	cells := make([]core.StyledDocument, len(widths))
	var style core.Style
	if _, header := row.(*ext.TableHeader); header {
		style = style.Bold(true)
	}
	j := 0
	for cell := row.FirstChild(); cell != nil && j < len(cells); cell = cell.NextSibling() {
		var out markdownOutput
		cellRenderer := r
		cellRenderer.out = &out
		cellRenderer.inlines(cell, style, "", 0)
		cells[j] = out.document(0)
		widths[j] = max(widths[j], min(32, TextWidth(cells[j].PlainText())), 1)
		j++
	}
	return cells
}

func markdownFitColumns(widths []int, available int) {
	total := 0
	for _, w := range widths {
		total += w
	}
	for total > available {
		widest := 0
		for j := 1; j < len(widths); j++ {
			if widths[j] > widths[widest] {
				widest = j
			}
		}
		widths[widest]--
		total--
	}
}

func (r markdownRenderer) tableRow(cells []core.StyledDocument, widths []int, align []ext.Alignment, prefix string) {
	wrapped := make([][]core.StyledLine, len(cells))
	height := 0
	for i, cell := range cells {
		wrapped[i] = WrapStyledLines(cell, widths[i])
		height = max(height, len(wrapped[i]))
	}
	for y := 0; y < height; y++ {
		if y > 0 {
			r.out.append("\n"+prefix, core.Style{})
		}
		for i, lines := range wrapped {
			if i > 0 {
				r.out.append(" │ ", core.NewStyle().Dim(true))
			}
			var content core.StyledLine
			if y < len(lines) {
				content = lines[y]
			}
			r.tableCell(content, widths[i], align[i], i == len(wrapped)-1)
		}
	}
}

func (r markdownRenderer) tableCell(line core.StyledLine, width int, alignment ext.Alignment, last bool) {
	padding := max(0, width-line.Width)
	left := 0
	switch alignment {
	case ext.AlignRight:
		left = padding
	case ext.AlignCenter:
		left = padding / 2
	}
	r.out.append(strings.Repeat(" ", left), core.Style{})
	for _, span := range line.Spans {
		r.out.append(span.Text, span.Style)
	}
	if !last {
		r.out.append(strings.Repeat(" ", padding-left), core.Style{})
	}
}
