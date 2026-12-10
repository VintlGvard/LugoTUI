package layout

import (
	"math"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

const maxTrackExtent = math.MaxInt32 / (core.MaxDepth + 2)

type gridTrack struct {
	core.GridTrack
	natural float64
	start   int
	size    int
}

func gridTracks(n *widgets.Node, key string, count int) []gridTrack {
	values, _ := n.Props[key].([]any)
	tracks := make([]gridTrack, max(len(values), count))
	for i, v := range values {
		if spec, ok := core.ParseGridTrack(v); ok {
			tracks[i].GridTrack = spec
		}
	}
	return tracks
}

func (t gridTrack) needsContent(extent int) bool {
	return t.Kind == core.GridAuto || extent < 0 && t.Kind != core.GridFixed
}

func resolveGridTracks(tracks []gridTrack, extent int, gap float64) int {
	used, fractions := gap*float64(max(0, len(tracks)-1)), 0.0
	for i := range tracks {
		t := &tracks[i]
		switch {
		case t.Kind == core.GridFixed:
			t.natural = t.Value
		case extent >= 0 && t.Kind == core.GridPercent:
			t.natural = t.Value * float64(extent)
		case extent >= 0 && t.Kind == core.GridFraction:
			fractions += t.Value
		}
		used += t.natural
	}
	free := max(0, float64(extent)-used)
	cursor := 0.0
	end := 0
	for i := range tracks {
		t := &tracks[i]
		size := t.natural
		if t.Kind == core.GridFraction && fractions > 0 {
			size = free * (t.Value / fractions)
		}
		t.start = int(math.Round(cursor))
		end = int(math.Round(min(maxTrackExtent, cursor+size)))
		t.size = end - t.start
		cursor = min(maxTrackExtent, cursor+size+gap)
	}
	return end
}

type TrackSpan struct {
	Start, Size int
}

func ResolveTrackSpans(specs []core.GridTrack, natural []int, extent, gap int) ([]TrackSpan, int) {
	tracks := make([]gridTrack, len(specs))
	for i, spec := range specs {
		tracks[i] = gridTrack{GridTrack: spec, natural: float64(natural[i])}
	}
	total := resolveGridTracks(tracks, extent, float64(gap))
	spans := make([]TrackSpan, len(tracks))
	for i, track := range tracks {
		spans[i] = TrackSpan{Start: track.start, Size: track.size}
	}
	return spans, total
}

type gridGeometry struct {
	columns, rows []gridTrack
	width, height int
}

func (m measurePass) measureGrid(n *widgets.Node, children []*widgets.Node, width, height int) gridGeometry {
	columns := gridTracks(n, "grid_columns", 1)
	if props, _ := n.Props["grid_columns"].([]any); len(props) == 0 {
		columns[0].GridTrack = core.GridTrack{Kind: core.GridFraction, Value: 1}
	}
	columnCount := len(columns)
	rows := gridTracks(n, "grid_rows", (len(children)+columnCount-1)/columnCount)
	for i, child := range children {
		column := &columns[i%columnCount]
		if column.needsContent(width) {
			iw, _ := m.intrinsic(child)
			iw = Bounded(child, "width", SizeProp(child, "width", -1, iw), -1)
			column.natural = max(column.natural, iw+float64(widgets.PropSides(child, "margin").Horizontal()))
		}
	}
	gap := widgets.Num(n, "gap", 0)
	contentW := resolveGridTracks(columns, width, gap)
	for i, child := range children {
		row := &rows[i/columnCount]
		if !row.needsContent(height) {
			continue
		}
		align := childAlign(n, child)
		margin := widgets.PropSides(child, "margin")
		cw := m.gridChildWidth(child, columns[i%columnCount].size, margin, align)
		h := m.measuredHeight(child, cw)
		h = Bounded(child, "height", SizeProp(child, "height", -1, h), -1)
		row.natural = max(row.natural, h+float64(margin.Vertical()))
	}
	return gridGeometry{columns: columns, rows: rows, width: contentW, height: resolveGridTracks(rows, height, gap)}
}

func (m measurePass) gridChildWidth(child *widgets.Node, span int, margin core.Sides, align string) int {
	available := max(0, span-margin.Horizontal())
	w := float64(available)
	if align != "stretch" {
		w, _ = m.intrinsic(child)
	}
	w = Bounded(child, "width", SizeProp(child, "width", span, w), span)
	return min(available, int(math.Round(w)))
}

func alignOffset(align string, free int) int {
	switch align {
	case "center":
		return free / 2
	case "end":
		return free
	}
	return 0
}

func (m measurePass) placeGrid(n *widgets.Node, children []*widgets.Node, inner, clip, viewport core.Rect) {
	grid := m.measureGrid(n, children, inner.W, inner.H)
	for i, child := range children {
		column, row := grid.columns[i%len(grid.columns)], grid.rows[i/len(grid.columns)]
		align := childAlign(n, child)
		margin := widgets.PropSides(child, "margin")
		w := m.gridChildWidth(child, column.size, margin, align)
		availableH := max(0, row.size-margin.Vertical())
		h := float64(availableH)
		if align != "stretch" {
			h = m.measuredHeight(child, w)
		}
		h = Bounded(child, "height", SizeProp(child, "height", row.size, h), row.size)
		ch := min(availableH, int(math.Round(h)))
		x := column.start + min(column.size, margin.Left) + alignOffset(align, max(0, column.size-margin.Horizontal()-w))
		y := row.start + min(row.size, margin.Top) + alignOffset(align, availableH-ch)
		m.placeWithViewport(child, core.Rect{X: inner.X + x, Y: inner.Y + y, W: w, H: ch}, clip, viewport)
	}
}
