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
	doc             *viewportDocument
	rows            []ViewportRow
	wrap            int
	Gutter          int
	format          *viewportFormat
	diff            *viewportDiff
	blocks, metrics *viewportBlocks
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
	doc, previous          *viewportDocument
	retained               int
	input                  viewportInput
	format                 *viewportFormat
	blocks, previousBlocks *viewportBlocks
}

func MeasureStyledViewport(n *Node, st *state.WidgetState) (int, bool) {
	if n.Type != "viewport" {
		return 0, false
	}
	input := viewportInputFor(n)
	if !input.rich && !input.code && !input.diff {
		return 0, false
	}
	measured := measureViewport(n, CachedViewport(st), input)
	n.Cache.ViewportMeasure = measured
	if measured.blocks != nil {
		return measured.blocks.maxWidth, true
	}
	return measured.doc.maxWidth, true
}

func measureViewport(n *Node, old *ViewportProjection, input viewportInput) viewportMeasure {
	m := viewportMeasure{input: input}
	if old != nil {
		m.previous = old.doc
		m.previousBlocks = old.metrics
	}
	if pending, ok := n.Cache.ViewportMeasure.(viewportMeasure); ok && pending.previous == m.previous &&
		pending.previousBlocks == m.previousBlocks && pending.input == input {
		return pending
	}
	if input.blocks.TextLen() != 0 {
		m.blocks = buildViewportBlocks(input.blocks, 0, m.previousBlocks, nil)
		return m
	}
	source := input.source
	if input.code || input.diff {
		m.format = prepareFormattedViewport(input, old)
		source = m.format.source
	}
	m.doc, m.retained = buildViewportDocument(source, input.rich || input.code || input.diff, m.previous)
	return m
}

func PrepareViewport(n *Node, st *state.WidgetState, width, height int) *ViewportProjection {
	old := CachedViewport(st)
	m := measureViewport(n, old, viewportInputFor(n))
	n.Cache.ViewportMeasure = nil
	syncDiffViewState(n, st, old, m.input)
	gutter := 0
	if Flag(n, "show_line_numbers") {
		lines := 0
		if m.blocks != nil {
			lines = m.blocks.lines
		} else {
			lines = len(m.doc.lines)
		}
		gutter = decimalDigits(lines) + 2
	}
	n.Cache.Scrollbar = Flag(n, "show_scrollbar") && width > 0
	if !n.Cache.Scrollbar && width >= 2 && Str(n, "show_scrollbar", "") == "auto" {
		candidate := projectViewportFor(n, st, old, m, gutter, width-1)
		if candidate.Len() > height {
			n.Cache.Scrollbar = true
			storeViewport(st, candidate)
			return candidate
		}
	}
	if n.Cache.Scrollbar {
		width--
	}
	p := projectViewportFor(n, st, old, m, gutter, width)
	storeViewport(st, p)
	return p
}

func projectViewportFor(n *Node, st *state.WidgetState, old *ViewportProjection, m viewportMeasure, gutter, width int) *ViewportProjection {
	if m.input.diff {
		return projectDiffViewport(n, st, old, m, width)
	}
	wrap := viewportWrap(n, width-gutter)
	if m.blocks != nil {
		return projectBlockViewport(old, m.blocks, gutter, wrap)
	}
	return projectViewport(old, m, gutter, wrap)
}

func projectBlockViewport(old *ViewportProjection, metrics *viewportBlocks, gutter, wrap int) *ViewportProjection {
	var previous *viewportBlocks
	if old != nil {
		if old.metrics == metrics && old.Gutter == gutter && old.wrap == wrap {
			return old
		}
		previous = old.blocks
	}
	rows := metrics
	if wrap != 0 && wrap < metrics.maxWidth {
		rows = buildViewportBlocks(metrics.doc, wrap, previous, metrics)
	}
	return &ViewportProjection{blocks: rows, metrics: metrics, Gutter: gutter, wrap: wrap}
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

func projectViewport(old *ViewportProjection, m viewportMeasure, gutter, wrap int) *ViewportProjection {
	doc, retained := m.doc, m.retained
	if old != nil && old.diff == nil && old.doc == doc && old.Gutter == gutter && old.wrap == wrap {
		if old.format == m.format {
			return old
		}
		p := *old
		p.format = m.format
		return &p
	}
	p := &ViewportProjection{doc: doc, Gutter: gutter, wrap: wrap, format: m.format}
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
		p.rows = appendViewportRows(p.rows, doc.lines[i], i, wrap, &scratch)
	}
	return p
}

func appendViewportRows(rows []ViewportRow, line viewportHardLine, i, wrap int, scratch *[]text.EditorRow) []ViewportRow {
	if wrap == 0 || line.width() <= wrap {
		return append(rows, ViewportRow{i, text.EditorRow{End: line.count()}})
	}
	if line.shaped == nil {
		for start := 0; start < line.count(); start += wrap {
			rows = append(rows, ViewportRow{i, text.EditorRow{Start: start, End: min(line.count(), start+wrap)}})
		}
		return rows
	}
	*scratch = line.shaped.Wrap((*scratch)[:0], wrap)
	for _, span := range *scratch {
		rows = append(rows, ViewportRow{i, span})
	}
	return rows
}

func (p *ViewportProjection) Len() int {
	if p.blocks != nil {
		return p.blocks.rows
	}
	if p.diff != nil {
		return len(p.diff.rows)
	}
	if p.rows == nil {
		return len(p.doc.lines)
	}
	return len(p.rows)
}

func (p *ViewportProjection) Width() int {
	if p.diff != nil {
		return p.diff.extentX
	}
	if p.wrap > 0 {
		return 0
	}
	if p.blocks != nil {
		return p.blocks.maxWidth
	}
	return p.doc.maxWidth
}

func (p *ViewportProjection) Row(i int) ViewportRow {
	if p.blocks != nil {
		return p.blocks.row(i)
	}
	if p.diff != nil {
		row := p.diff.rows[i]
		if row.left.line < 0 {
			return row.right.row()
		}
		return row.left.row()
	}
	if p.rows == nil {
		return ViewportRow{i, text.EditorRow{End: p.doc.lines[i].count()}}
	}
	return p.rows[i]
}

func (p *ViewportProjection) RetainAnchor(old *ViewportProjection, offset int) int {
	if old == nil || p == old || offset >= old.Len() {
		return offset
	}
	anchor := old.Row(max(0, offset))
	if p.blocks != nil {
		return p.blocks.anchor(anchor)
	}
	if old.blocks != nil || p.doc != old.doc && !strings.HasPrefix(p.doc.source, old.doc.source) {
		return offset
	}
	if p.diff != nil {
		return p.diffAnchor(anchor)
	}
	if p.rows == nil {
		return anchor.Line
	}
	return max(0, sort.Search(len(p.rows), func(i int) bool {
		row := p.rows[i]
		return row.Line > anchor.Line || row.Line == anchor.Line && row.Span.Start > anchor.Span.Start
	})-1)
}

func ViewportBody(n *Node, p *ViewportProjection) core.Rect {
	body := ViewportArea(n)
	if n.Cache.Scrollbar {
		body.W = max(0, body.W-1)
	}
	gutter := min(body.W, p.Gutter)
	body.X += gutter
	body.W -= gutter
	return body
}
