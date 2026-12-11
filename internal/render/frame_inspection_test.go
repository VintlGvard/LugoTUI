package render

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestFrameInspectionCountsChangedCellsAndDetaches(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(10, 4)

	var cb CellBuffer
	var ctx widgets.Context
	draw := func() { Draw(&ctx, &cb, s, 10, 4, "") }
	wide := func(cb *CellBuffer, _, _ int) {
		cb.SetContent(2, 1, '界', nil, tcell.StyleDefault)
	}
	for _, tc := range []struct {
		name    string
		overlay OverlayPainter
		dirty   int
	}{
		{name: "first frame", dirty: 40},
		{name: "new wide cell", overlay: wide, dirty: 2},
		{name: "unchanged", overlay: wide},
		{name: "cleared row", dirty: 2},
		{name: "untouched", dirty: 0},
	} {
		metrics := cb.InspectFrame(tc.overlay, draw)
		if metrics.DirtyCells != tc.dirty || cb.inspection != nil {
			t.Fatalf("%s: dirty cells = %d, want %d; probe retained: %t", tc.name, metrics.DirtyCells, tc.dirty, cb.inspection != nil)
		}
	}
	cb.InspectFrame(wide, draw)
	draw()
	if ch, _, _, _ := s.GetContent(2, 1); ch != ' ' {
		t.Fatalf("unmeasured frame painted stale overlay: %q", ch)
	}
}
