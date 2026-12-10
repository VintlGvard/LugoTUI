package tuitest

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func assertLayoutBounds(t *testing.T, p *Pilot, id string, want tui.Rect) {
	t.Helper()
	if got, ok := p.Bounds(id); !ok || got != want {
		t.Fatalf("%s bounds = %+v (found=%v), want %+v", id, got, ok, want)
	}
}

func TestPilotGridTrackParityAndClipping(t *testing.T) {
	views := map[string]Option{
		"Go": WithView(tui.Grid(
			tui.Text("a").SetID("a").MinWidth(9), tui.Text("b").SetID("b"),
			tui.Text("cat").SetID("c"), tui.Text("d").SetID("d"), tui.Text("e").SetID("e"),
		).GridColumns(4, "20%", "auto", "1fr").GridRows(1, "1fr").Gap(1)),
		"Lua": WithSource(`return {view=ui.grid{
		  grid_columns={4,"20%","auto","1fr"}, grid_rows={1,"1fr"}, gap=1,
		  ui.text{id="a",text="a",min_width=9}, ui.text{id="b",text="b"},
		  ui.text{id="c",text="cat"}, ui.text{id="d",text="d"}, ui.text{id="e",text="e"},
		}}`),
	}
	for name, view := range views {
		t.Run(name, func(t *testing.T) {
			p := New(t, WithSize(21, 8), view)
			assertLayoutBounds(t, p, "a", tui.Rect{W: 4, H: 1})
			assertLayoutBounds(t, p, "b", tui.Rect{X: 5, W: 4, H: 1})
			assertLayoutBounds(t, p, "c", tui.Rect{X: 10, W: 3, H: 1})
			assertLayoutBounds(t, p, "d", tui.Rect{X: 14, W: 7, H: 1})
			assertLayoutBounds(t, p, "e", tui.Rect{Y: 2, W: 4, H: 6})
			p.Resize(7, 8)
			p.AssertHidden("d")
			p.AssertHidden("c")
			assertLayoutBounds(t, p, "b", tui.Rect{X: 5, W: 1, H: 1})
			p.Resize(21, 8)
			assertLayoutBounds(t, p, "d", tui.Rect{X: 14, W: 7, H: 1})
		})
	}
}

func TestPilotFlexWrapMeasuresLinesAndKeepsFocus(t *testing.T) {
	views := map[string]Option{
		"Go": WithView(tui.Column(tui.Row(
			tui.Button("A").SetID("a").Size(4, 1), tui.Button("B").SetID("b").Size(5, 2),
			tui.Button("C").SetID("c").Size(4, 1),
		).FlexWrap(true).Gap(1), tui.Text("tail").SetID("tail"))),
		"Lua": WithSource(`return {view=ui.column{
		  ui.row{flex_wrap=true,gap=1,
		    ui.button{id="a",text="A",width=4,height=1}, ui.button{id="b",text="B",width=5,height=2},
		    ui.button{id="c",text="C",width=4,height=1}}, ui.text{id="tail",text="tail"},
		}}`),
	}
	for name, view := range views {
		t.Run(name, func(t *testing.T) {
			p := New(t, WithSize(11, 8), view)
			assertLayoutBounds(t, p, "b", tui.Rect{X: 5, W: 5, H: 2})
			assertLayoutBounds(t, p, "c", tui.Rect{Y: 3, W: 4, H: 1})
			assertLayoutBounds(t, p, "tail", tui.Rect{Y: 4, W: 11, H: 1})
			p.Press("Tab", "Tab")
			p.AssertFocus("c")
			p.Resize(16, 8)
			assertLayoutBounds(t, p, "c", tui.Rect{X: 11, W: 4, H: 1})
			assertLayoutBounds(t, p, "tail", tui.Rect{Y: 2, W: 16, H: 1})
			p.AssertFocus("c")
		})
	}
}

func TestPilotBoxWrapsInColumnsWithFiniteHeight(t *testing.T) {
	p := New(t, WithSize(20, 7), WithView(tui.Box(
		tui.Text("a").SetID("a").Size(3, 2), tui.Text("b").SetID("b").Size(4, 3),
		tui.Text("c").SetID("c").Size(2, 3),
	).FlexWrap(true).Gap(1)))
	assertLayoutBounds(t, p, "a", tui.Rect{W: 3, H: 2})
	assertLayoutBounds(t, p, "b", tui.Rect{Y: 3, W: 4, H: 3})
	assertLayoutBounds(t, p, "c", tui.Rect{X: 5, W: 2, H: 3})
}

func TestPilotGridScrollWithClippedAnchorAndIndependentPortal(t *testing.T) {
	p := New(t, WithSize(16, 7), WithView(tui.Column(tui.Scroll(tui.Grid(
		tui.Text("one").Height(1), tui.Text("target").SetID("target").Height(1),
		tui.Text("tail").Height(6),
		tui.Button("tip").SetID("tip").Size(5, 1).AnchorTo("target", tui.AnchorBelow),
		tui.Text("portal").SetID("portal").Layer(tui.LayerToast).Absolute(9, 5).Size(6, 1),
	).GridColumns("1fr").MaxWidth(8)).Height(3).SetID("scroll"), tui.Button("base").SetID("base"))))
	assertLayoutBounds(t, p, "target", tui.Rect{Y: 1, W: 8, H: 1})
	assertLayoutBounds(t, p, "tip", tui.Rect{Y: 2, W: 5, H: 1})
	portal := tui.Rect{X: 9, Y: 5, W: 6, H: 1}
	assertLayoutBounds(t, p, "portal", portal)
	p.Click("tip")
	p.AssertFocus("tip")
	p.ScrollAt(0, 0, 2)
	p.AssertHidden("tip")
	if p.Focus() == "tip" {
		t.Fatal("clipped anchor retained focus")
	}
	assertLayoutBounds(t, p, "portal", portal)
}

func TestPilotEmptyGridTracksReserveSpace(t *testing.T) {
	p := New(t, WithSize(10, 6), WithSource(`return {view=ui.column{
	  ui.grid{grid_columns={},grid_rows={2,"auto"},gap=1}, ui.text{id="tail",text="Tail"},
	}}`))
	assertLayoutBounds(t, p, "tail", tui.Rect{Y: 3, W: 10, H: 1})
}
