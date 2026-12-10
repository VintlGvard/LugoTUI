package state

import (
	"sort"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type ClusterRange struct {
	Start, End int
}

type EditorPaintRange struct {
	ClusterRange
	Style core.Style
}

type EditorMarkSet struct {
	Spans []core.EditorSpan
	Paint []EditorPaintRange
	Atoms []ClusterRange
}

type EditorMarks struct {
	Declared   []core.EditorSpan
	Live       *EditorMarkSet
	Undo, Redo []*EditorMarkSet
}

func (s *WidgetState) Marks() *EditorMarks {
	if s.Primitive == nil {
		return nil
	}
	return s.Primitive.editorMarks
}

func (s *WidgetState) LiveMarks() *EditorMarkSet {
	if m := s.Marks(); m != nil {
		return m.Live
	}
	return nil
}

func (s *WidgetState) SetMarks(m *EditorMarks) {
	if s.Primitive == nil {
		if m == nil {
			return
		}
		s.Primitive = &PrimitiveState{}
	}
	s.Primitive.editorMarks = m
}

func (s *WidgetState) ClearLiveMarks() {
	if m := s.Marks(); m != nil && (m.Live != nil || len(m.Undo)+len(m.Redo) > 0) {
		s.SetMarks(&EditorMarks{Declared: m.Declared})
	}
}

func (m *EditorMarkSet) atomAt(index int) (ClusterRange, bool) {
	if m == nil || len(m.Atoms) == 0 {
		return ClusterRange{}, false
	}
	pos := sort.Search(len(m.Atoms), func(i int) bool { return m.Atoms[i].End > index })
	if pos == len(m.Atoms) || m.Atoms[pos].Start >= index {
		return ClusterRange{}, false
	}
	return m.Atoms[pos], true
}

func (m *EditorMarkSet) Snap(index, direction int) int {
	atom, inside := m.atomAt(index)
	if !inside {
		return index
	}
	if direction < 0 || direction == 0 && index-atom.Start <= atom.End-index {
		return atom.Start
	}
	return atom.End
}

func (s *WidgetState) MoveEditorCursor(target int, extend bool) {
	old := s.Cursor
	s.Cursor = s.LiveMarks().Snap(target, target-old)
	if extend {
		if s.Anchor < 0 {
			s.Anchor = old
		}
	} else {
		s.Anchor = -1
	}
}
