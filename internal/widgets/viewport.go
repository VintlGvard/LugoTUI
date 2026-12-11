package widgets

import (
	"sort"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

type viewportHardLine struct {
	start, end int
	first      int
	shaped     *text.LineGeometry
}

func (l viewportHardLine) count() int {
	if l.shaped != nil {
		return l.shaped.Count()
	}
	return l.end - l.start
}

func (l viewportHardLine) width() int {
	if l.shaped != nil {
		return l.shaped.Width()
	}
	return l.count()
}

type viewportDocument struct {
	source                string
	lines                 []viewportHardLine
	maxWidth, prefixWidth int
	expandTabs            bool
}

func buildViewportDocument(source string, expandTabs bool, old *viewportDocument) (*viewportDocument, int) {
	if old != nil && old.expandTabs != expandTabs {
		old = nil
	}
	if old != nil && source == old.source {
		return old, len(old.lines)
	}
	start, first, retained := 0, 0, 0
	doc := &viewportDocument{source: source, expandTabs: expandTabs}
	if old != nil && strings.HasPrefix(source, old.source) {
		retained = len(old.lines) - 1
		tail := old.lines[retained]
		start, first = tail.start, tail.first
		doc.maxWidth = old.prefixWidth
	}
	doc.lines = make([]viewportHardLine, retained, retained+1+strings.Count(source[start:], "\n"))
	if retained > 0 {
		copy(doc.lines, old.lines[:retained])
	}
	for {
		part, _, more := strings.Cut(source[start:], "\n")
		next := start + len(part) + 1
		if more {
			part = strings.TrimSuffix(part, "\r")
		}
		line := viewportHardLine{start: start, end: start + len(part), first: first}
		if !text.IsASCII(part) {
			geometry := text.ShapeLine(part, expandTabs)
			line.shaped = &geometry
		}
		doc.lines = append(doc.lines, line)
		doc.prefixWidth, doc.maxWidth = doc.maxWidth, max(doc.maxWidth, line.width())
		if !more {
			return doc, retained
		}
		start, first = next, first+line.count()+1
	}
}

type ViewportProjection struct {
	doc    *viewportDocument
	rows   []ViewportRow
	wrap   int
	Gutter int
}

type ViewportRow struct {
	Line int
	Span text.EditorRow
}

func CachedViewport(st *state.WidgetState) *ViewportProjection {
	if st == nil || st.Collection == nil {
		return nil
	}
	p, _ := st.Collection.ViewportCache.(*ViewportProjection)
	return p
}

func RichViewportDocument(n *Node) (core.StyledDocument, bool) {
	if n.Type != "viewport" {
		return core.StyledDocument{}, false
	}
	doc, ok := n.Props["document"].(core.StyledDocument)
	return doc, ok
}

type viewportMeasure struct {
	doc, previous *viewportDocument
	retained      int
}

func MeasureRichViewport(n *Node, st *state.WidgetState, styled core.StyledDocument) int {
	var previous *viewportDocument
	if old := CachedViewport(st); old != nil {
		previous = old.doc
	}
	doc, retained := buildViewportDocument(styled.PlainText(), true, previous)
	if doc != previous {
		n.Cache.ViewportMeasure = viewportMeasure{doc, previous, retained}
	}
	return doc.maxWidth
}

func viewportGeometry(n *Node, old *ViewportProjection) (*viewportDocument, int) {
	var previous *viewportDocument
	if old != nil {
		previous = old.doc
	}
	source := n.Cache.LastPropText
	if n.Cache.LayoutBound {
		source = n.Cache.LayoutText
	}
	styled, rich := RichViewportDocument(n)
	if rich {
		source = styled.PlainText()
	}
	if pending, ok := n.Cache.ViewportMeasure.(viewportMeasure); ok {
		n.Cache.ViewportMeasure = nil
		if rich && pending.previous == previous && pending.doc.source == source {
			return pending.doc, pending.retained
		}
	}
	return buildViewportDocument(source, rich, previous)
}

func PrepareViewport(n *Node, st *state.WidgetState, width, height int) *ViewportProjection {
	old := CachedViewport(st)
	doc, retained := viewportGeometry(n, old)
	gutter := 0
	if Flag(n, "show_line_numbers") {
		gutter = decimalDigits(len(doc.lines)) + 2
	}
	n.Cache.Scrollbar = Flag(n, "show_scrollbar") && width > 0
	if !n.Cache.Scrollbar && width >= 2 && Str(n, "show_scrollbar", "") == "auto" {
		candidate := projectViewport(old, doc, retained, gutter, viewportWrap(n, width-1-gutter))
		if candidate.Len() > height {
			n.Cache.Scrollbar = true
			storeViewport(st, candidate)
			return candidate
		}
	}
	if n.Cache.Scrollbar {
		width--
	}
	p := projectViewport(old, doc, retained, gutter, viewportWrap(n, width-gutter))
	storeViewport(st, p)
	return p
}

func storeViewport(st *state.WidgetState, p *ViewportProjection) {
	if st.Collection == nil {
		st.Collection = &state.CollectionState{}
	}
	st.Collection.ViewportCache = p
}

func decimalDigits(n int) int {
	digits := 1
	for n >= 10 {
		n /= 10
		digits++
	}
	return digits
}

func viewportWrap(n *Node, width int) int {
	if Flag(n, "soft_wrap") {
		return max(1, width)
	}
	return 0
}

func projectViewport(old *ViewportProjection, doc *viewportDocument, retained, gutter, wrap int) *ViewportProjection {
	if old != nil && old.doc == doc && old.Gutter == gutter && old.wrap == wrap {
		return old
	}
	p := &ViewportProjection{doc: doc, Gutter: gutter, wrap: wrap}
	if wrap == 0 || doc.maxWidth <= wrap {
		return p
	}
	if old == nil || old.wrap != wrap {
		retained = 0
	}
	keptRows := 0
	if retained > 0 && old.rows != nil {
		keptRows = sort.Search(len(old.rows), func(i int) bool { return old.rows[i].Line >= retained })
	} else {
		retained = 0
	}
	p.rows = make([]ViewportRow, keptRows, keptRows+len(doc.lines)-retained)
	if keptRows > 0 {
		copy(p.rows, old.rows[:keptRows])
	}
	var scratch []text.EditorRow
	for i := retained; i < len(doc.lines); i++ {
		line := doc.lines[i]
		if line.width() <= wrap {
			p.rows = append(p.rows, ViewportRow{i, text.EditorRow{End: line.count()}})
		} else if line.shaped == nil {
			for start := 0; start < line.count(); start += wrap {
				p.rows = append(p.rows, ViewportRow{i, text.EditorRow{Start: start, End: min(line.count(), start+wrap)}})
			}
		} else {
			scratch = line.shaped.Wrap(scratch[:0], wrap)
			for _, span := range scratch {
				p.rows = append(p.rows, ViewportRow{i, span})
			}
		}
	}
	return p
}

func (p *ViewportProjection) Len() int {
	if p.rows == nil {
		return len(p.doc.lines)
	}
	return len(p.rows)
}

func (p *ViewportProjection) Width() int {
	if p.wrap > 0 {
		return 0
	}
	return p.doc.maxWidth
}

func (p *ViewportProjection) Row(i int) ViewportRow {
	if p.rows == nil {
		return ViewportRow{i, text.EditorRow{End: p.doc.lines[i].count()}}
	}
	return p.rows[i]
}

func (p *ViewportProjection) RetainAnchor(old *ViewportProjection, offset int) int {
	if old == nil || p == old || offset >= old.Len() ||
		(p.doc != old.doc && !strings.HasPrefix(p.doc.source, old.doc.source)) {
		return offset
	}
	anchor := old.Row(max(0, offset))
	if p.rows == nil {
		return anchor.Line
	}
	return max(0, sort.Search(len(p.rows), func(i int) bool {
		row := p.rows[i]
		return row.Line > anchor.Line || row.Line == anchor.Line && row.Span.Start > anchor.Span.Start
	})-1)
}

func ViewportBody(n *Node, p *ViewportProjection) core.Rect {
	body := ChildViewport(n)
	gutter := min(body.W, p.Gutter)
	body.X += gutter
	body.W -= gutter
	return body
}
