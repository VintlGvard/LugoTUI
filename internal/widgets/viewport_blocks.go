package widgets

import (
	"sort"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type viewportBlocks struct {
	doc                 core.StyledDocument
	left, right         *viewportBlocks
	leaf                *ViewportProjection
	metrics             *viewportDocument
	rows, lines, glyphs int
	maxWidth, wrap      int
}

func buildViewportBlocks(doc core.StyledDocument, wrap int, previous, geometry *viewportBlocks) *viewportBlocks {
	return projectViewportBlocks(doc, wrap, previous, geometry, 0)
}

func projectViewportBlocks(doc core.StyledDocument, wrap int, previous, geometry *viewportBlocks, offset int) *viewportBlocks {
	if cached := previous.find(doc, offset); cached != nil && cached.wrap == wrap {
		return cached
	}
	p := &viewportBlocks{doc: doc, wrap: wrap}
	a, b, branch := doc.SplitBlocks()
	if branch {
		p.left = projectViewportBlocks(a, wrap, previous, geometry, offset)
		p.right = projectViewportBlocks(b, wrap, previous, geometry, offset+a.TextLen()+len(core.StyledBlockSeparator))
		p.rows = p.left.rows + 1 + p.right.rows
		p.lines = p.left.lines + 1 + p.right.lines
		p.glyphs = p.left.glyphs + len(core.StyledBlockSeparator) + p.right.glyphs
		p.maxWidth = max(p.left.maxWidth, p.right.maxWidth)
		return p
	}
	if cached := geometry.find(doc, offset); cached != nil {
		p.metrics = cached.metrics
	} else {
		p.metrics, _ = buildViewportDocument(doc.PlainText(), true, nil)
	}
	p.leaf = projectViewport(nil, viewportMeasure{doc: p.metrics}, 0, wrap)
	p.lines, p.rows = len(p.metrics.lines), p.leaf.Len()
	last := p.metrics.lines[p.lines-1]
	p.glyphs = last.first + last.count()
	p.maxWidth = p.metrics.maxWidth
	return p
}

func (p *viewportBlocks) find(doc core.StyledDocument, offset int) *viewportBlocks {
	if p == nil || offset < 0 || offset+doc.TextLen() > p.doc.TextLen() {
		return nil
	}
	if offset == 0 && p.doc == doc {
		return p
	}
	if p.left == nil {
		return nil
	}
	if offset < p.left.doc.TextLen() {
		return p.left.find(doc, offset)
	}
	return p.right.find(doc, offset-p.left.doc.TextLen()-len(core.StyledBlockSeparator))
}

func (p *viewportBlocks) row(index int) ViewportRow {
	if p.leaf != nil {
		return p.leaf.Row(index)
	}
	if index < p.left.rows {
		return p.left.row(index)
	}
	if index == p.left.rows {
		return ViewportRow{Line: p.left.lines}
	}
	row := p.right.row(index - p.left.rows - 1)
	row.Line += p.left.lines + 1
	return row
}

func (p *viewportBlocks) line(index int) viewportHardLine {
	if p.leaf != nil {
		return p.metrics.lines[index]
	}
	if index < p.left.lines {
		return p.left.line(index)
	}
	if index == p.left.lines {
		offset := p.left.doc.TextLen() + 1
		return viewportHardLine{start: offset, end: offset, first: p.left.glyphs + 1}
	}
	line := p.right.line(index - p.left.lines - 1)
	line.start += p.left.doc.TextLen() + len(core.StyledBlockSeparator)
	line.end += p.left.doc.TextLen() + len(core.StyledBlockSeparator)
	line.first += p.left.glyphs + len(core.StyledBlockSeparator)
	return line
}

func (p *viewportBlocks) anchor(anchor ViewportRow) int {
	if p.leaf != nil {
		if p.leaf.rows == nil {
			return min(anchor.Line, p.rows-1)
		}
		return max(0, sort.Search(p.rows, func(i int) bool {
			row := p.leaf.rows[i]
			return row.Line > anchor.Line || row.Line == anchor.Line && row.Span.Start > anchor.Span.Start
		})-1)
	}
	if anchor.Line < p.left.lines {
		return p.left.anchor(anchor)
	}
	if anchor.Line == p.left.lines {
		return p.left.rows
	}
	anchor.Line -= p.left.lines + 1
	return p.left.rows + 1 + p.right.anchor(anchor)
}
