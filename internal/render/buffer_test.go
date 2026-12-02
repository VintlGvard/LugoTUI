package render

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/gdamore/tcell/v2"
)

func TestCellBufferWideContinuationAndCanvas(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(10, 4)

	var cb CellBuffer
	cb.Begin(sim, 10, 4)
	cb.SetContent(1, 0, '界', nil, tcell.StyleDefault)
	if !cb.back[0*10+2].continuation {
		t.Fatal("expected continuation flag after wide rune")
	}
	cb.SetContent(2, 0, 'A', nil, tcell.StyleDefault)
	if cb.back[0*10+1].mainc != ' ' {
		t.Fatalf("expected overwritten wide rune lead cell to clear to space, got %q", cb.back[0*10+1].mainc)
	}

	cb.SetContent(4, 1, '界', nil, tcell.StyleDefault)
	cb.FillRect(core.Rect{X: 5, Y: 1, W: 2, H: 1}, tcell.StyleDefault)
	if cb.back[1*10+4].mainc != ' ' {
		t.Fatalf("expected FillRect over continuation cell to clear lead cell, got %q", cb.back[1*10+4].mainc)
	}

	if !cb.Flush(sim) {
		t.Fatal("expected initial Flush to report changes")
	}
	if cb.Flush(sim) {
		t.Fatal("expected identical frame Flush to report no changes")
	}
	if !cb.SyncCursor(sim, true, 3, 2) {
		t.Fatal("expected initial cursor sync to report change")
	}
	if cb.SyncCursor(sim, true, 3, 2) {
		t.Fatal("expected unchanged cursor sync to report false")
	}

	canvas := &canvasImpl{
		screen:  sim,
		cr:      core.Rect{X: 1, Y: 1, W: 6, H: 2},
		clip:    core.Rect{X: 1, Y: 1, W: 6, H: 2},
		focused: true,
		baseSt:  tcell.StyleDefault,
	}
	canvas.Print(0, 0, "hi")
	canvas.LineH(0, 1, 3, '-')
	if canvas.Width() != 6 || canvas.Height() != 2 || !canvas.IsFocused() {
		t.Fatalf("unexpected canvas metadata: w=%d h=%d focused=%v", canvas.Width(), canvas.Height(), canvas.IsFocused())
	}
	mc, _, _, _ := sim.GetContent(1, 1)
	if mc != 'h' {
		t.Fatalf("expected clipped canvas print at (1,1) = 'h', got %q", mc)
	}
}
