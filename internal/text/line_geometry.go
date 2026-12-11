package text

import (
	"sort"

	"github.com/rivo/uniseg"
)

const TabSpaces = "    "

type LineGeometry struct {
	length int
	points []lineBoundary
}

type lineBoundary struct{ offset, column int32 }

func ShapeLine(line string, expandTabs bool) LineGeometry {
	return shapeLine(line, expandTabs, nil)
}

func shapeLine(line string, expandTabs bool, reuse []lineBoundary) LineGeometry {
	if IsASCII(line) {
		return LineGeometry{length: len(line)}
	}
	if cap(reuse) == 0 {
		reuse = make([]lineBoundary, 1, min(len(line)+1, 128))
	}
	points := reuse[:1]
	g := uniseg.NewGraphemes(line)
	var offset, column int32
	for g.Next() {
		glyph := g.Str()
		width := g.Width()
		if expandTabs && glyph == "\t" {
			width = len(TabSpaces) - int(column)%len(TabSpaces)
		}
		offset += int32(len(glyph))
		column += int32(width)
		points = append(points, lineBoundary{offset, column})
	}
	return LineGeometry{length: len(points) - 1, points: points}
}

func (g LineGeometry) Count() int { return g.length }

func (g LineGeometry) Offset(i int) int {
	if g.points == nil {
		return i
	}
	return int(g.points[i].offset)
}

func (g LineGeometry) BoundaryAtOrAfter(offset int) int {
	if g.points == nil {
		return offset
	}
	return sort.Search(len(g.points), func(i int) bool { return int(g.points[i].offset) >= offset })
}

func (g LineGeometry) Column(start, end int) int {
	if g.points == nil {
		return end - start
	}
	return int(g.points[end].column - g.points[start].column)
}

func (g LineGeometry) Width() int { return g.Column(0, g.length) }

func (g LineGeometry) ClusterAt(row EditorRow, column int) int {
	return clusterAtColumn(row, column, g.Column)
}

func (g LineGeometry) VisibleColumns(row EditorRow, left, right int) (int, int) {
	return visibleColumns(row, left, right, g.Column)
}

func (g LineGeometry) Wrap(dst []EditorRow, width int) []EditorRow {
	if width <= 0 || g.Width() <= width {
		return append(dst, EditorRow{End: g.length})
	}
	if g.points == nil {
		return wrapASCIIColumns(dst, g.length, width)
	}
	return appendCharRows(dst, 0, g.length, width, 0, g.Column)
}

func wrapASCIIColumns(dst []EditorRow, length, width int) []EditorRow {
	for start := 0; start < length; start += width {
		dst = append(dst, EditorRow{Start: start, End: min(start+width, length)})
	}
	return dst
}
