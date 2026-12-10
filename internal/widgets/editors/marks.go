package editors

import (
	"fmt"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func ReconcileMarks(n, before *widgets.Node, s *state.WidgetState) error {
	if n == before {
		return nil
	}
	raw := n.Props["editor_spans"]
	current := s.Marks()
	if raw == nil && current == nil {
		return nil
	}
	declared, err := core.ParseEditorSpans(raw)
	if err != nil {
		return spanError(n, err)
	}
	if current != nil && before != nil && before.Type == n.Type && widgets.Str(before, "bind", "") == widgets.Str(n, "bind", "") && slices.Equal(declared, current.Declared) {
		return nil
	}
	if len(declared) == 0 {
		s.SetMarks(nil)
		return nil
	}
	marks, err := compileMarks(declared, s.EditorClusters(), false)
	if err != nil {
		return spanError(n, err)
	}
	s.SetMarks(&state.EditorMarks{Declared: declared, Live: marks})
	if s.Anchor >= 0 && s.Anchor != s.Cursor {
		direction := s.Cursor - s.Anchor
		s.Cursor = marks.Snap(s.Cursor, direction)
		s.Anchor = marks.Snap(s.Anchor, -direction)
	} else {
		s.Cursor = marks.Snap(s.Cursor, 0)
		if s.Anchor >= 0 {
			s.Anchor = s.Cursor
		}
	}
	return nil
}

func spanError(n *widgets.Node, err error) error {
	return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: "editor_spans", Err: err}
}

type spanEndpoint struct {
	span, offset int
	end          bool
}

func compileMarks(spans []core.EditorSpan, clusters []string, rebase bool) (*state.EditorMarkSet, error) {
	if len(spans) == 0 {
		return nil, nil
	}
	endpoints := make([]spanEndpoint, 0, 2*len(spans))
	for i, span := range spans {
		endpoints = append(endpoints, spanEndpoint{span: i, offset: span.Start}, spanEndpoint{span: i, offset: span.End, end: true})
	}
	slices.SortFunc(endpoints, func(a, b spanEndpoint) int { return a.offset - b.offset })
	ranges := make([]state.ClusterRange, len(spans))
	index, offset := 0, 0
	for _, point := range endpoints {
		for offset < point.offset && index < len(clusters) {
			offset += len(clusters[index])
			index++
		}
		resolved, boundary := index, offset
		if offset != point.offset {
			if offset < point.offset || !rebase || spans[point.span].Atomic {
				return nil, fmt.Errorf("span %d offset %d is not a grapheme boundary", point.span, point.offset)
			}
			if !point.end {
				resolved--
				boundary -= len(clusters[resolved])
			}
		}
		if point.end {
			ranges[point.span].End = resolved
			if rebase {
				spans[point.span].End = boundary
			}
		} else {
			ranges[point.span].Start = resolved
			if rebase {
				spans[point.span].Start = boundary
			}
		}
	}
	return compileMarkRanges(spans, ranges)
}

func compileMarkRanges(spans []core.EditorSpan, ranges []state.ClusterRange) (*state.EditorMarkSet, error) {
	set := &state.EditorMarkSet{Spans: spans}
	for i, span := range spans {
		r := ranges[i]
		if span.Atomic {
			set.Atoms = append(set.Atoms, r)
		}
		style := core.NewStyle().FG(span.FG).BG(span.BG)
		if span.Bold {
			style = style.Bold(true)
		}
		if span.Italic {
			style = style.Italic(true)
		}
		if !style.IsZero() {
			set.Paint = append(set.Paint, state.EditorPaintRange{ClusterRange: r, Style: style})
		}
	}
	slices.SortFunc(set.Atoms, func(a, b state.ClusterRange) int { return a.Start - b.Start })
	for i := 1; i < len(set.Atoms); i++ {
		if set.Atoms[i].Start < set.Atoms[i-1].End {
			return nil, fmt.Errorf("atomic editor spans must not overlap")
		}
	}
	return set, nil
}

func rebaseMarks(live *state.EditorMarkSet, clusters []string, start, end, insertedBytes int) (*state.EditorMarkSet, error) {
	if live == nil {
		return nil, nil
	}
	delta := insertedBytes - (end - start)
	updated := make([]core.EditorSpan, 0, len(live.Spans))
	for _, span := range live.Spans {
		switch {
		case span.End <= start:
		case span.Start >= end:
			span.Start += delta
			span.End += delta
		case span.Start >= start && span.End <= end:
			continue
		default:
			if span.Start >= start {
				span.Start = start + insertedBytes
			}
			if span.End <= end {
				span.End = start
			} else {
				span.End += delta
			}
		}
		updated = append(updated, span)
	}
	return compileMarks(updated, clusters, true)
}
