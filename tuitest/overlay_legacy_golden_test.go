package tuitest

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestLegacyOverlayModalAbsoluteZIndexGolden(t *testing.T) {
	root := tui.Box(
		tui.Column(
			tui.Text("Base Header").SetID("hdr"),
			tui.Button("Base Action", "noop").SetID("base_btn"),
		).SetID("base_col"),
		tui.Box(
			tui.Text("Z2-TOP").SetID("z2_txt"),
		).SetID("abs_z2").Absolute(4, 3).Width(12).Height(3).Border(true).ZIndex(2),
		tui.Box(
			tui.Text("Z1-LOW").SetID("z1_txt"),
		).SetID("abs_z1").Absolute(2, 2).Width(12).Height(3).Border(true).ZIndex(1),
		tui.Overlay(
			tui.Column(
				tui.Text("Legacy Modal").SetID("m_title"),
				tui.Input("").SetID("m_inp"),
			).SetID("m_col"),
		).SetID("legacy_modal").Modal(true).Backdrop("dim").Absolute(10, 4).Width(24).Height(5).Border(true),
	).SetID("root")

	pilot := New(t,
		WithSize(44, 12),
		WithView(root),
		WithAction("noop", func(*tui.Runtime, any) error { return nil }),
	)

	pilot.AssertFocus("m_inp")
	pilot.AssertGolden("legacy_overlay_b1")
	pilot.AssertGoldenStyled("legacy_overlay_b1")
}
