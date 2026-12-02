package state

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

func EditorPositions(g []string, width int, multiline bool) [][2]int {
	p := make([][2]int, len(g)+1)
	x, y := 0, 0
	for i, s := range g {
		if multiline && s != "\n" && x+text.TextWidth(s) > width && x > 0 {
			x = 0
			y++
		}
		p[i] = [2]int{x, y}
		if s == "\n" && multiline {
			x = 0
			y++
		} else {
			x += text.TextWidth(s)
		}
	}
	p[len(g)] = [2]int{x, y}
	return p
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
