package text

import (
	"sort"
	"unicode"
	"unicode/utf8"
)

type EditorWrap uint8

const (
	NoEditorWrap EditorWrap = iota
	CharEditorWrap
	WordEditorWrap
)

type EditorRow struct {
	Start, End int
	Number     int
}

type EditorLines struct {
	Rows         []EditorRow
	LogicalLines int
	cells        []int32
	hardBreaks   []int
}

func IsLineBreak(cluster string) bool {
	return cluster == "\n" || cluster == "\r\n" || cluster == "\r"
}

func IsWordSpace(cluster string) bool {
	r, _ := utf8.DecodeRuneInString(cluster)
	return unicode.IsSpace(r)
}

func WrapEditorLines(clusters []string, width int, multiline bool, wrap EditorWrap, mask *string) EditorLines {
	l := EditorLines{cells: make([]int32, len(clusters)+1), LogicalLines: 1}
	maskWidth := 0
	if mask != nil {
		maskWidth = TextWidth(*mask)
		if wrap == WordEditorWrap {
			wrap = CharEditorWrap
		}
	}
	width = max(1, width)
	start := 0
	for i, cluster := range clusters {
		l.cells[i+1] = l.cells[i]
		if multiline && IsLineBreak(cluster) {
			l.appendRows(clusters, start, i, width, wrap)
			l.hardBreaks = append(l.hardBreaks, i)
			l.LogicalLines++
			start = i + 1
		} else if mask != nil {
			l.cells[i+1] += int32(maskWidth)
		} else {
			l.cells[i+1] += int32(TextWidth(cluster))
		}
	}
	l.appendRows(clusters, start, len(clusters), width, wrap)
	return l
}

func (l *EditorLines) appendRows(clusters []string, start, end, width int, wrap EditorWrap) {
	number := l.LogicalLines
	if wrap == CharEditorWrap {
		l.Rows = appendCharRows(l.Rows, start, end, width, number, l.Column)
		return
	}
	for wrap != NoEditorWrap && l.Column(start, end) > width {
		stop, wordBreak, seenWord := start, start, false
		for stop < end {
			space := wrap == WordEditorWrap && IsWordSpace(clusters[stop])
			if stop > start && l.Column(start, stop+1) > width && !(space && seenWord) {
				if wordBreak > start {
					stop = wordBreak
				}
				break
			}
			stop++
			if space && seenWord {
				wordBreak = stop
			}
			seenWord = seenWord || !space
		}
		l.Rows = append(l.Rows, EditorRow{Start: start, End: stop, Number: number})
		if stop == end {
			return
		}
		start, number = stop, 0
	}
	l.Rows = append(l.Rows, EditorRow{Start: start, End: end, Number: number})
}

func (l *EditorLines) Column(start, index int) int {
	return int(l.cells[index] - l.cells[start])
}

func appendCharRows(dst []EditorRow, start, end, width, number int, column func(int, int) int) []EditorRow {
	for column(start, end) > width {
		stop := start + 1
		for stop < end && column(start, stop+1) <= width {
			stop++
		}
		dst = append(dst, EditorRow{Start: start, End: stop, Number: number})
		if stop == end {
			return dst
		}
		start, number = stop, 0
	}
	return append(dst, EditorRow{Start: start, End: end, Number: number})
}

func (l *EditorLines) RowRange(scroll, height int) (int, int) {
	start := min(len(l.Rows), max(0, scroll))
	return start, min(len(l.Rows), max(start, scroll+height))
}

func (l *EditorLines) Position(index int) [2]int {
	index = max(0, min(index, len(l.cells)-1))
	row := sort.Search(len(l.Rows), func(i int) bool { return l.Rows[i].Start > index }) - 1
	return [2]int{l.Column(l.Rows[row].Start, index), row}
}

func (l *EditorLines) NearestPosition(x, y int) int {
	if y >= len(l.Rows) {
		return len(l.cells) - 1
	}
	row := l.Rows[max(0, y)]
	return l.nearestColumn(row.Start, row.End, x)
}

func (l *EditorLines) MoveVertical(index, step int, hardLine bool) int {
	if hardLine {
		row := sort.SearchInts(l.hardBreaks, index)
		if next := row + step; next >= 0 && next < l.LogicalLines {
			start, end := l.logicalRange(next)
			from, _ := l.logicalRange(row)
			return l.nearestColumn(start, end, l.Column(from, index))
		}
		return index
	}
	position := l.Position(index)
	x, y := position[0], position[1]+step
	if y < 0 || y >= len(l.Rows) {
		return index
	}
	row := l.Rows[y]
	end := row.End
	if y+1 < len(l.Rows) && end == l.Rows[y+1].Start {
		end--
	}
	return l.nearestColumn(row.Start, end, x)
}

func (l *EditorLines) logicalRange(row int) (start, end int) {
	if row > 0 {
		start = l.hardBreaks[row-1] + 1
	}
	end = len(l.cells) - 1
	if row < len(l.hardBreaks) {
		end = l.hardBreaks[row]
	}
	return start, end
}

func (l *EditorLines) nearestColumn(start, end, x int) int {
	index := start + sort.Search(end-start, func(i int) bool {
		return l.Column(start, start+i) >= x
	})
	if index > start && x-l.Column(start, index-1) <= l.Column(start, index)-x {
		return index - 1
	}
	return index
}

func (l *EditorLines) ClusterAt(row EditorRow, column int) int {
	return clusterAtColumn(row, column, l.Column)
}

func clusterAtColumn(row EditorRow, target int, column func(int, int) int) int {
	return row.Start + sort.Search(row.End-row.Start, func(i int) bool {
		return column(row.Start, row.Start+i+1) > target
	})
}

func (l *EditorLines) VisibleColumns(row EditorRow, left, right int) (int, int) {
	return visibleColumns(row, left, right, l.Column)
}

func visibleColumns(row EditorRow, left, right int, column func(int, int) int) (int, int) {
	start := clusterAtColumn(row, left, column)
	end := start + sort.Search(row.End-start, func(i int) bool {
		return column(row.Start, start+i) >= right
	})
	return start, end
}

func (l *EditorLines) Positions() [][2]int {
	p := make([][2]int, len(l.cells))
	for y, row := range l.Rows {
		for i := row.Start; i <= row.End; i++ {
			p[i] = [2]int{l.Column(row.Start, i), y}
		}
	}
	return p
}
