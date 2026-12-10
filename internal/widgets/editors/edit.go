package editors

import (
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func editRange(s *state.WidgetState, target int) (int, int) {
	length := len(s.EditorClusters())
	cursor := min(max(0, s.Cursor), length)
	if s.Anchor >= 0 && s.Anchor != cursor {
		target = s.Anchor
	}
	target = min(max(0, target), length)
	live := s.LiveMarks()
	if target == cursor {
		cursor = live.Snap(cursor, 0)
		return cursor, cursor
	}
	return live.Snap(min(cursor, target), -1), live.Snap(max(cursor, target), 1)
}

func SelectedText(s *state.WidgetState) (string, bool) {
	a, b := editRange(s, s.Cursor)
	if a == b {
		return "", false
	}
	g := s.EditorClusters()
	return s.Value[byteOffset(g, len(s.Value), a):byteOffset(g, len(s.Value), b)], true
}

func byteOffset(clusters []string, length, index int) int {
	if index <= len(clusters)/2 {
		offset := 0
		for _, cluster := range clusters[:index] {
			offset += len(cluster)
		}
		return offset
	}
	for _, cluster := range clusters[index:] {
		length -= len(cluster)
	}
	return length
}

func indexAfterByte(clusters []string, length, target int) int {
	if target <= length/2 {
		offset, index := 0, 0
		for offset < target {
			offset += len(clusters[index])
			index++
		}
		return index
	}
	index := len(clusters)
	for index > 0 && length-len(clusters[index-1]) >= target {
		length -= len(clusters[index-1])
		index--
	}
	return index
}

func Insert(n *widgets.Node, s *state.WidgetState, value string) (bool, error) {
	a, b := editRange(s, s.Cursor)
	return replace(n, s, a, b, value)
}

func InsertInto(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, value string) error {
	a, b := editRange(s, s.Cursor)
	return commitReplacement(ctx, n, s, a, b, value)
}

func DeleteTo(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, target int) error {
	a, b := editRange(s, target)
	return commitReplacement(ctx, n, s, a, b, "")
}

func commitReplacement(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, a, b int, value string) error {
	if a == b && value == "" {
		return nil
	}
	next := state.CloneWidgetState(s)
	next.Clusters, next.Indexed = s.Clusters, s.Indexed
	changed, err := replace(n, next, a, b, value)
	if err != nil || !changed {
		return err
	}
	return ctx.Changed(n, next)
}

func replace(n *widgets.Node, s *state.WidgetState, a, b int, inserted string) (bool, error) {
	if a == b && inserted == "" {
		return false, nil
	}
	g := s.EditorClusters()
	start, end := byteOffset(g, len(s.Value), a), byteOffset(g, len(s.Value), b)
	limit := int(widgets.Num(n, "char_limit", 0))
	if (inserted == "" || limit <= 0) && len(s.Value)-(end-start)+len(inserted) > core.MaxText {
		return false, ErrInputLimit
	}
	value := s.Value[:start] + inserted + s.Value[end:]
	if value == s.Value {
		return false, nil
	}
	clusters := text.Graphemes(value)
	if limit > 0 && inserted != "" && len(clusters) > limit {
		remaining := max(0, limit-(len(g)-(b-a)))
		if remaining == 0 {
			return false, nil
		}
		insertion := text.Graphemes(inserted)
		inserted = inserted[:byteOffset(insertion, len(inserted), min(remaining, len(insertion)))]
		value = s.Value[:start] + inserted + s.Value[end:]
		if value == s.Value {
			return false, nil
		}
		clusters = text.Graphemes(value)
	}
	if len(value) > core.MaxText {
		return false, ErrInputLimit
	}
	live, err := rebaseMarks(s.LiveMarks(), clusters, start, end, len(inserted))
	if err != nil {
		return false, spanError(n, err)
	}
	state.SaveEdit(s)
	if m := s.Marks(); m != nil {
		undo := append(slices.Clone(m.Undo), m.Live)
		if first := len(undo) - len(s.Undo); first > 0 {
			clear(undo[:first])
			undo = undo[first:]
		}
		s.SetMarks(&state.EditorMarks{Declared: m.Declared, Live: live, Undo: undo})
	}
	s.SetEditorValue(value, clusters)
	s.Cursor = live.Snap(indexAfterByte(clusters, len(value), start+len(inserted)), 1)
	s.Anchor, s.Selected = -1, 0
	return true, nil
}

func RestoreEdit(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, redo bool) error {
	if (redo && len(s.Redo) == 0) || (!redo && len(s.Undo) == 0) {
		return nil
	}
	next := state.CloneWidgetState(s)
	from, to := &next.Undo, &next.Redo
	if redo {
		from, to = to, from
	}
	last := len(*from) - 1
	*to = append(*to, s.Value)
	next.Value = (*from)[last]
	(*from)[last] = ""
	*from = (*from)[:last]
	next.Cursor, next.Anchor = len(next.EditorClusters()), -1
	if m := next.Marks(); m != nil {
		marks := *m
		source, dest := &marks.Undo, &marks.Redo
		if redo {
			source, dest = dest, source
		}
		*dest = append(slices.Clone(*dest), m.Live)
		marks.Live = nil
		if end := len(*source); end > 0 {
			marks.Live = (*source)[end-1]
			*source = (*source)[:end-1]
		}
		next.SetMarks(&marks)
	}
	return ctx.Changed(n, next)
}
