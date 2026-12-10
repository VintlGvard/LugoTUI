package core

import "strings"

type TextPos struct {
	Line int
	Col  int
}

func (p TextPos) Before(other TextPos) bool {
	if p.Line != other.Line {
		return p.Line < other.Line
	}
	return p.Col < other.Col
}

type TextRange struct {
	Anchor TextPos
	Focus  TextPos
}

func (r TextRange) Empty() bool {
	return r.Anchor == r.Focus
}

func (r TextRange) Normalized() (TextPos, TextPos) {
	if r.Focus.Before(r.Anchor) {
		return r.Focus, r.Anchor
	}
	return r.Anchor, r.Focus
}

func (r TextRange) Contains(pos TextPos) bool {
	if r.Empty() {
		return false
	}
	start, end := r.Normalized()
	return !pos.Before(start) && pos.Before(end)
}

func clampTextPos(pos TextPos, lineLengths []int) TextPos {
	if len(lineLengths) == 0 {
		return TextPos{}
	}
	line := max(0, min(pos.Line, len(lineLengths)-1))
	col := max(0, min(pos.Col, max(0, lineLengths[line])))
	return TextPos{Line: line, Col: col}
}

func (r TextRange) Clamp(lineLengths []int) TextRange {
	return TextRange{
		Anchor: clampTextPos(r.Anchor, lineLengths),
		Focus:  clampTextPos(r.Focus, lineLengths),
	}
}

func (r TextRange) Extract(lines [][]string) string {
	if len(lines) == 0 || r.Empty() {
		return ""
	}
	lengths := make([]int, len(lines))
	for i, line := range lines {
		lengths[i] = len(line)
	}
	clamped := r.Clamp(lengths)
	if clamped.Empty() {
		return ""
	}
	start, end := clamped.Normalized()
	var b strings.Builder
	for lineIdx := start.Line; lineIdx <= end.Line; lineIdx++ {
		if lineIdx > start.Line {
			b.WriteByte('\n')
		}
		line := lines[lineIdx]
		from := 0
		if lineIdx == start.Line {
			from = start.Col
		}
		to := len(line)
		if lineIdx == end.Line {
			to = end.Col
		}
		for col := from; col < to; col++ {
			b.WriteString(line[col])
		}
	}
	return b.String()
}

type SelectionState struct {
	NodeID   string
	Revision uint64
	Range    TextRange
	Active   bool
}

func (s SelectionState) Empty() bool {
	return !s.Active || s.NodeID == "" || s.Range.Empty()
}

func (s SelectionState) ValidFor(nodeID string, revision uint64) bool {
	return s.Active && s.NodeID != "" && s.NodeID == nodeID && s.Revision == revision
}

func (s SelectionState) Normalized() (TextPos, TextPos) {
	return s.Range.Normalized()
}

func (s *SelectionState) Clear() {
	if s != nil {
		*s = SelectionState{}
	}
}
