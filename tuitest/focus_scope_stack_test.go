package tuitest

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotFocusScopeStackM1M2EscRestoreAndZReorder(t *testing.T) {
	root := tui.Box(
		tui.Column(
			tui.Input("").SetID("base_a"),
			tui.Input("").SetID("base_b"),
			tui.Button("OpenM1", "open_m1").SetID("open_m1_btn"),
		).SetID("base_col"),
		tui.Modal("m1", "Modal 1",
			tui.Column(
				tui.Input("").SetID("m1_a"),
				tui.Input("").SetID("m1_b"),
				tui.Button("OpenM2", "open_m2").SetID("open_m2_btn"),
			).SetID("m1_col"),
		).Layer(tui.LayerDialog).ZIndex(1).Hidden(true).Left(4).Top(1).Width(24).Height(7),
		tui.Modal("m2", "Modal 2",
			tui.Column(
				tui.Input("").SetID("m2_a"),
				tui.Input("").SetID("m2_b"),
			).SetID("m2_col"),
		).Layer(tui.LayerDialog).ZIndex(2).Hidden(true).Left(10).Top(3).Width(24).Height(6),
	).SetID("root")

	pilot := New(t,
		WithSize(44, 12),
		WithView(root),
		WithAction("open_m1", func(rt *tui.Runtime, _ any) error {
			return rt.Patch("m1", map[string]any{"hidden": false})
		}),
		WithAction("open_m2", func(rt *tui.Runtime, _ any) error {
			return rt.Patch("m2", map[string]any{"hidden": false})
		}),
		WithAction("raise_m1", func(rt *tui.Runtime, _ any) error {
			return rt.Patch("m1", map[string]any{"z_index": 10})
		}),
		WithAction("lower_m1", func(rt *tui.Runtime, _ any) error {
			return rt.Patch("m1", map[string]any{"z_index": 1})
		}),
	)

	pilot.AssertFocus("base_a")
	pilot.Press("tab")
	pilot.AssertFocus("base_b")

	if err := pilot.Program().Send("open_m1", nil); err != nil {
		t.Fatal(err)
	}
	pilot.Drain()
	pilot.AssertFocus("m1_a")

	pilot.Press("tab")
	pilot.AssertFocus("m1_b")

	if err := pilot.Program().Send("open_m2", nil); err != nil {
		t.Fatal(err)
	}
	pilot.Drain()
	pilot.AssertFocus("m2_a")

	pilot.Press("tab")
	pilot.AssertFocus("m2_b")

	if err := pilot.Program().Send("raise_m1", nil); err != nil {
		t.Fatal(err)
	}
	pilot.Drain()
	pilot.AssertFocus("m1_b")

	if err := pilot.Program().Send("lower_m1", nil); err != nil {
		t.Fatal(err)
	}
	pilot.Drain()
	pilot.AssertFocus("m2_b")

	pilot.Press("esc")
	pilot.AssertFocus("m1_b")

	pilot.Press("esc")
	pilot.AssertFocus("base_b")
}
