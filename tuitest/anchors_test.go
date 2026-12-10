package tuitest

import (
	"sync/atomic"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotAnchoredOverlayFollowsScrollAndDropsFocusWhenClipped(t *testing.T) {
	var clicks atomic.Int32
	p := New(t, WithSize(20, 10), WithView(tui.Column(
		tui.Scroll(
			tui.Text("first").Height(1),
			tui.Text("target").SetID("target").Height(1),
			tui.Text("tail").Height(10),
			tui.Button("Popup", "popup").SetID("popup").Size(7, 1).
				AnchorTo("target", tui.AnchorBelow),
		).SetID("sc").Height(3),
		tui.Button("Base").SetID("base"),
	)),
		WithAction("popup", func(*tui.Runtime, any) error { clicks.Add(1); return nil }),
		WithAction("scroll_one", func(rt *tui.Runtime, _ any) error {
			return rt.ScrollTo("sc", 1)
		}),
	)
	assertY := func(want int) {
		t.Helper()
		if bounds, ok := p.Bounds("popup"); !ok || bounds.Y != want || !p.Visible("popup") {
			t.Fatalf("anchor bounds=%+v visible=%v, want y=%d", bounds, p.Visible("popup"), want)
		}
	}
	assertY(2)
	p.Click("popup")
	p.AssertFocus("popup")
	if err := p.Program().Send("scroll_one", nil); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	assertY(1)
	p.ScrollAt(0, 0, 1)
	p.AssertHidden("popup")
	if p.Focus() == "popup" || clicks.Load() != 1 {
		t.Fatalf("clipped anchor retained focus or received wheel: %q, clicks=%d", p.Focus(), clicks.Load())
	}
	p.ClickAt(1, 2)
	if clicks.Load() != 1 {
		t.Fatal("unresolved anchor received a click")
	}
	p.ScrollAt(0, 0, -2)
	assertY(2)
}

func TestPilotLuaAnchorFlipsAtViewportEdge(t *testing.T) {
	p := New(t, WithSize(12, 4), WithSource(`
return { view=ui.box{
  ui.text{id='target',text='Target',position='absolute',left=9,top=2,width=3,height=1},
  ui.text{id='tip',text='Tip',width=6,height=2,anchor={target='target',placement='below'}},
} }`))
	check := func(x, y int) {
		t.Helper()
		if b, ok := p.Bounds("tip"); !ok || b.X != x || b.Y != y || !p.Visible("tip") {
			t.Fatalf("tip=%+v visible=%v, want (%d,%d)", b, p.Visible("tip"), x, y)
		}
	}
	check(6, 0)
	p.Resize(20, 8)
	check(9, 3)
}
