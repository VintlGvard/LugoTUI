package input

import (
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

var diffKeymap = &CompiledKeymap{chords: []CompiledChord{
	{Steps: []terminal.KeySpec{terminal.ParseKeySpec("]"), terminal.ParseKeySpec("c")}, Action: "next"},
	{Steps: []terminal.KeySpec{terminal.ParseKeySpec("["), terminal.ParseKeySpec("c")}, Action: "previous"},
}}

func resumeDiffChord(ctx *widgets.Context, n *widgets.Node, chord *ChordState, e *tcell.EventKey) bool {
	if chord.diffOwner == "" {
		return false
	}
	if n == nil || n.ID != chord.diffOwner {
		chord.Reset()
		return false
	}
	p := widgets.CurrentDiffViewport(ctx, n)
	if p == nil {
		chord.Reset()
		return false
	}
	if action, status := diffKeymap.MatchChord(chord, e); status == ChordMatched {
		moveDiffHunk(ctx, n, p, action == "next")
	}
	return true
}

func handleDiffKey(ctx *widgets.Context, n *widgets.Node, chord *ChordState, e *tcell.EventKey) bool {
	if e.Key() != tcell.KeyRune || e.Modifiers() != tcell.ModNone {
		return false
	}
	switch e.Rune() {
	case 'n', 'p', 'z', ' ', '[', ']':
	default:
		return false
	}
	p := widgets.CurrentDiffViewport(ctx, n)
	if p == nil {
		return false
	}
	switch e.Rune() {
	case 'n', 'p':
		moveDiffHunk(ctx, n, p, e.Rune() == 'n')
	case 'z', ' ':
		widgets.ToggleDiffFold(ctx, n, p, e.Rune() == ' ')
	default:
		if _, status := diffKeymap.MatchChord(chord, e); status != ChordPending {
			return false
		}
		chord.diffOwner = n.ID
	}
	return true
}

func moveDiffHunk(ctx *widgets.Context, n *widgets.Node, p *widgets.ViewportProjection, next bool) {
	s := ctx.State[n.ID]
	if offset, ok := p.SelectDiffHunk(s, next); ok {
		layout.MoveScroll(s, s.ScrollX, offset)
	}
}
