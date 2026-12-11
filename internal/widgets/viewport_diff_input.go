package widgets

import (
	"maps"
	"sort"

	"github.com/VintlGvard/LugoTUI/internal/state"
)

func syncDiffViewState(n *Node, s *state.WidgetState, old *ViewportProjection, input viewportInput) {
	if s.Collection == nil {
		return
	}
	if s.Collection.DiffTarget != 0 && (!input.diff || old == nil || old.diff == nil || old.format.input.source != input.source) {
		s.Collection.DiffTarget = 0
	}
	folds := s.Collection.DiffFolds
	if folds == nil {
		return
	}
	if !input.diff || folds.Source != input.source {
		s.Collection.DiffFolds = nil
		return
	}
	if declared := Flag(n, "collapse_context"); declared != folds.DeclaredContext {
		updated := *folds
		updated.DeclaredContext, updated.Context = declared, declared
		s.Collection.DiffFolds = &updated
	}
}

func (p *ViewportProjection) diffNavigationRow(s *state.WidgetState) int {
	line := s.Collection.DiffTarget - 1
	if line >= 0 {
		row := p.diffRowAt(line)
		if box := s.ScrollBox; box != nil && box.Measured && min(row, box.MaxY) == s.Scroll {
			return row
		}
	}
	return min(p.Len()-1, max(0, s.Scroll))
}

func (p *ViewportProjection) SelectDiffHunk(s *state.WidgetState, next bool) (int, bool) {
	hunks := p.format.diff.Hunks
	rows := p.diff.lineRows
	top := p.diffNavigationRow(s)
	index := sort.Search(len(hunks), func(i int) bool { return int(rows[hunks[i].Start])-1 >= top })
	if !next {
		index--
	} else if index < len(hunks) && int(rows[hunks[index].Start])-1 == top {
		index++
	}
	if index < 0 || index >= len(hunks) {
		return 0, false
	}
	s.Collection.DiffTarget = hunks[index].Start + 1
	return int(rows[hunks[index].Start]) - 1, true
}

func CurrentDiffViewport(ctx *Context, n *Node) *ViewportProjection {
	if _, diff := DiffViewportMode(n); !diff || Flag(n, "disabled") || Hidden(n) {
		return nil
	}
	p := CachedViewport(ctx.State[n.ID])
	if p == nil || p.diff == nil || p.format.input.source != ctx.Text(n) {
		return nil
	}
	return p
}

func ToggleDiffFold(ctx *Context, n *Node, p *ViewportProjection, hunk bool) {
	s := ctx.State[n.ID]
	declared := Flag(n, "collapse_context")
	next := state.DiffFolds{Source: p.format.input.source, DeclaredContext: declared, Context: declared}
	if f := s.Collection.DiffFolds; f != nil && f.Source == next.Source {
		next.Hunks = f.Hunks
		if f.DeclaredContext == declared {
			next.Context = f.Context
		}
	}
	if hunk {
		line := p.Row(p.diffNavigationRow(s)).Line
		hunks := p.format.diff.Hunks
		i := sort.Search(len(hunks), func(i int) bool { return hunks[i].Start > line }) - 1
		if i < 0 || line >= hunks[i].End || hunks[i].End <= hunks[i].Start+1 {
			return
		}
		next.Hunks = maps.Clone(next.Hunks)
		if next.Hunks == nil {
			next.Hunks = make(map[int]struct{})
		}
		start := hunks[i].Start
		if _, folded := next.Hunks[start]; folded {
			delete(next.Hunks, start)
		} else {
			next.Hunks[start] = struct{}{}
		}
	} else {
		next.Context = !next.Context
	}
	s.Collection.DiffFolds = &next
	ctx.LayoutDirty = true
}
