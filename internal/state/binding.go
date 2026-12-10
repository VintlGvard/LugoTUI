package state

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

func EditorPositions(g []string, width int, multiline bool) [][2]int {
	wrap := text.NoEditorWrap
	if multiline {
		wrap = text.CharEditorWrap
	}
	lines := text.WrapEditorLines(g, width, multiline, wrap, nil)
	return lines.Positions()
}

func (s *WidgetState) EditorClusters() []string {
	if !s.Indexed || s.IndexedValue != s.Value {
		s.Clusters = text.Graphemes(s.Value)
		s.Positions = nil
		s.IndexedValue = s.Value
		s.Indexed = true
	}
	return s.Clusters
}

func (s *WidgetState) EditorIndex(width int, multiline bool) ([]string, [][2]int) {
	g := s.EditorClusters()
	if s.Positions == nil || s.IndexedWidth != width || s.IndexedMultiline != multiline {
		s.Positions = EditorPositions(g, width, multiline)
		s.IndexedWidth = width
		s.IndexedMultiline = multiline
	}
	return g, s.Positions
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
