package state

import (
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
		s.SetEditorValue(s.Value, text.Graphemes(s.Value))
	}
	return s.Clusters
}

func (s *WidgetState) SetEditorValue(value string, clusters []string) {
	s.Value, s.IndexedValue, s.Clusters = value, value, clusters
	s.Indexed, s.Positions = true, nil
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
