package state

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

func EditorPositions(g []string, width int, multiline bool) [][2]int {
	p := make([][2]int, len(g)+1)
	countEditorRows(g, width, multiline, p)
	return p
}

func EditorLineCount(value string, width int) int {
	return countEditorRows(text.Graphemes(value), width, true, nil)
}

func countEditorRows(g []string, width int, multiline bool, positions [][2]int) int {
	x, y := 0, 0
	for i, s := range g {
		cells := text.TextWidth(s)
		if multiline && s != "\n" && x+cells > width && x > 0 {
			x = 0
			y++
		}
		if positions != nil {
			positions[i] = [2]int{x, y}
		}
		if s == "\n" && multiline {
			x = 0
			y++
		} else {
			x += cells
		}
	}
	if positions != nil {
		positions[len(g)] = [2]int{x, y}
	}
	return y + 1
}

func (s *WidgetState) EditorIndex(width int, multiline bool) ([]string, [][2]int) {
	if !s.Indexed || s.IndexedValue != s.Value {
		s.Clusters = text.Graphemes(s.Value)
		s.Positions = nil
		s.IndexedValue = s.Value
	}
	if s.Positions == nil || s.IndexedWidth != width || s.IndexedMultiline != multiline {
		s.Positions = EditorPositions(s.Clusters, width, multiline)
		s.IndexedWidth = width
		s.IndexedMultiline = multiline
	}
	s.Indexed = true
	return s.Clusters, s.Positions
}

func SaveEdit(s *WidgetState) {
	s.Undo = append(s.Undo, s.Value)
	total := 0
	for _, v := range s.Undo {
		total += len(v)
	}
	for len(s.Undo) > 1 && (len(s.Undo) > 64 || total > core.MaxText) {
		total -= len(s.Undo[0])
		s.Undo[0] = ""
		s.Undo = s.Undo[1:]
	}
	s.Redo = nil
}

func ReplaceSelection(s *WidgetState, replacement string) {
	g := text.Graphemes(s.Value)
	a, b := s.Cursor, s.Cursor
	if s.Anchor >= 0 {
		a, b = min(a, s.Anchor), max(b, s.Anchor)
	}
	a = max(0, min(a, len(g)))
	b = max(a, min(b, len(g)))
	s.Value = strings.Join(g[:a], "") + replacement + strings.Join(g[b:], "")
	s.Cursor = a + len(text.Graphemes(replacement))
	s.Anchor = -1
}
