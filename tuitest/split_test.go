package tuitest

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotSplitResizeAndDrag(t *testing.T) {
	t.Run("Go", func(t *testing.T) {
		root := tui.Split(tui.Text("Left").SetID("first"), tui.Text("Right").SetID("second"))
		root.SetID("split").Ratio(.5).MinSize(4)
		p := New(t, WithView(root), WithSize(25, 5), WithClock(tui.NewVirtualClock(time.Time{})))
		p.AssertFocus("split")
		assertSplitBounds(t, p, 12, 12, false)
		p.Press("Right")
		assertSplitBounds(t, p, 13, 11, false)
		p.Drag(13, 2, 24, 2)
		assertSplitBounds(t, p, 20, 4, false)
		p.Resize(11, 5)
		assertSplitBounds(t, p, 6, 4, false)
		p.Resize(1, 1)
		assertSplitBounds(t, p, 0, 0, false)
		p.Resize(25, 5)
		assertSplitBounds(t, p, 20, 4, false)
		p.Press("Esc")
		assertSplitBounds(t, p, 20, 4, false)
	})
	t.Run("Lua", func(t *testing.T) {
		p := New(t, WithSource(`return {view=ui.split {id="split",axis="vertical",split_size=2,min_size=2,
  ui.text {id="first",text="Top"},ui.text {id="second",text="Bottom"}}}`),
			WithSize(25, 8), WithClock(tui.NewVirtualClock(time.Time{})))
		assertSplitBounds(t, p, 2, 5, true)
		p.Press("Down")
		assertSplitBounds(t, p, 3, 4, true)
		p.Drag(6, 3, 6, 6)
		assertSplitBounds(t, p, 5, 2, true)
		p.Resize(25, 4)
		assertSplitBounds(t, p, 2, 1, true)
		p.Resize(25, 8)
		assertSplitBounds(t, p, 5, 2, true)
	})
}

func assertSplitBounds(t *testing.T, p *Pilot, first, second int, vertical bool) {
	t.Helper()
	a, aOK := p.Bounds("first")
	b, bOK := p.Bounds("second")
	if !aOK || !bOK || vertical && (a.H != first || b.H != second) || !vertical && (a.W != first || b.W != second) {
		t.Fatalf("pane bounds = %+v / %+v, expected axis sizes %d / %d", a, b, first, second)
	}
}
