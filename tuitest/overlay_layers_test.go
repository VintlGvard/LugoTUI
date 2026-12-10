package tuitest

import (
	"sync/atomic"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func TestPilotCrossSubtreeZIndexWithLayerMatchesPaintAndHitTest(t *testing.T) {
	var earlyClicks, lateClicks atomic.Int32
	root := tui.Row(
		tui.Box(
			tui.Button("EARLY-TOP", "early").SetID("early_btn").Layer(tui.LayerPopup).ZIndex(100).Left(6).Top(3).Width(14).Height(3),
		).SetID("early_branch").Width(20).Height(10),
		tui.Box(
			tui.Button("LATE-LOW", "late").SetID("late_btn").Layer(tui.LayerPopup).ZIndex(0).Left(6).Top(3).Width(14).Height(3),
		).SetID("late_branch").Width(20).Height(10),
	).SetID("root")

	pilot := New(t,
		WithSize(40, 10),
		WithView(root),
		WithAction("early", func(*tui.Runtime, any) error {
			earlyClicks.Add(1)
			return nil
		}),
		WithAction("late", func(*tui.Runtime, any) error {
			lateClicks.Add(1)
			return nil
		}),
	)

	pilot.AssertContains("EARLY-TOP")
	pilot.AssertNotContains("LATE-LOW")

	pilot.ClickAt(10, 4)
	if earlyClicks.Load() != 1 || lateClicks.Load() != 0 {
		t.Fatalf("overlap click mismatch: early=%d late=%d", earlyClicks.Load(), lateClicks.Load())
	}
}

func TestPilotPortalInsideScrollNotClippedAndBackdropDoesNotDimUpperLayer(t *testing.T) {
	var portalClicks atomic.Int32
	scrollItems := make([]*tui.Node, 10)
	for i := range scrollItems {
		scrollItems[i] = tui.Text("Scroll row line").Height(1)
	}
	scrollItems = append(scrollItems,
		tui.Portal(
			tui.LayerCritical,
			tui.Button("CRIT-OK", "crit").SetID("crit_btn").Color("#ffffff", "#000000"),
		).SetID("crit_portal").Left(2).Top(7).Width(16).Height(3).Border(true),
	)

	root := tui.Box(
		tui.Column(
			tui.Text("BASE-DIM").SetID("base_txt").Color("#ffffff", "#000000"),
			tui.Scroll(scrollItems...).SetID("scr").Width(22).Height(4).Border(true),
		).SetID("base_col"),
		tui.Modal(
			"dlg",
			"Dialog",
			tui.Input("").SetID("dlg_inp"),
		).Layer(tui.LayerDialog).Backdrop("dim").Left(20).Top(2).Width(20).Height(5),
	).SetID("root")

	pilot := New(t,
		WithSize(44, 12),
		WithView(root),
		WithAction("crit", func(*tui.Runtime, any) error {
			portalClicks.Add(1)
			return nil
		}),
	)

	portalBounds, ok := pilot.Bounds("crit_portal")
	if !ok {
		t.Fatal("expected crit_portal bounds")
	}
	if portalBounds.Y != 7 || portalBounds.H != 3 {
		t.Fatalf("portal clipped or mispositioned by scroll parent: %+v", portalBounds)
	}
	pilot.AssertContains("CRIT-OK")

	baseCell, ok1 := pilot.Cell(0, 0)
	critCell, ok2 := pilot.Cell(4, 8)
	if !ok1 || !ok2 {
		t.Fatal("expected valid cells")
	}
	baseFG, _, baseAttr := baseCell.Style.Decompose()
	critFG, _, critAttr := critCell.Style.Decompose()
	wantWhite := tcell.NewRGBColor(0xff, 0xff, 0xff)
	if baseAttr&tcell.AttrDim == 0 && baseFG == wantWhite {
		t.Fatalf("expected base cell to be dimmed by dialog backdrop, fg=%v attr=%v", baseFG, baseAttr)
	}
	if critAttr&tcell.AttrDim != 0 || critFG != wantWhite {
		t.Fatalf("critical portal above dialog must NOT be dimmed by dialog backdrop, fg=%v attr=%v", critFG, critAttr)
	}

	pilot.Click("crit_btn")
	if portalClicks.Load() != 1 {
		t.Fatalf("portal click count = %d, want 1", portalClicks.Load())
	}
	pilot.AssertFocus("dlg_inp")
	pilot.AssertGolden("portal_layers_b2")
	pilot.AssertGoldenStyled("portal_layers_b2")

	var scrollPortalClicks atomic.Int32
	scrItems := make([]*tui.Node, 12)
	for i := range scrItems {
		scrItems[i] = tui.Text("Row item").Height(1)
	}
	scrItems = append(scrItems,
		tui.Portal(
			tui.LayerPopup,
			tui.Button("POP-OK", "pop_hit").SetID("pop_btn"),
		).SetID("scr_portal").Left(22).Top(5).Width(14).Height(3).Border(true),
	)
	scrPilot := New(t,
		WithSize(40, 10),
		WithView(tui.Box(tui.Scroll(scrItems...).SetID("scr_only").Width(18).Height(4).Border(true)).SetID("sroot")),
		WithAction("pop_hit", func(*tui.Runtime, any) error {
			scrollPortalClicks.Add(1)
			return nil
		}),
	)
	scrPilot.Scroll("scr_only", 4)
	bAfter, ok := scrPilot.Bounds("scr_portal")
	if !ok || bAfter.X != 22 || bAfter.Y != 5 || bAfter.H != 3 {
		t.Fatalf("portal moved or clipped after parent scroll: ok=%v bounds=%+v", ok, bAfter)
	}
	scrPilot.Click("pop_btn")
	if scrollPortalClicks.Load() != 1 {
		t.Fatalf("scrolled portal click count = %d, want 1", scrollPortalClicks.Load())
	}
}

func TestPilotModalClickThroughCriticalToastAndNonModalPassthrough(t *testing.T) {
	var basePress, baseRelease, baseWheel, lowDlgClicks, toastClicks, popupClicks atomic.Int32

	baseNode := tui.Box(
		tui.Button("BaseBtn", "base_click").SetID("base_btn").Height(3),
	).SetID("base_area").Width(18).Height(6).OnRawMouse(func(ev tui.MouseEvent) bool {
		switch ev.Action {
		case tui.MousePress:
			basePress.Add(1)
		case tui.MouseRelease:
			baseRelease.Add(1)
		case tui.MouseWheel:
			baseWheel.Add(1)
		}
		return false
	})

	root := tui.Box(
		baseNode,
		tui.Modal("low_dlg", "Low",
			tui.Button("LowBtn", "low_click").SetID("low_btn"),
		).Layer(tui.LayerDialog).ZIndex(1).Left(2).Top(7).Width(16).Height(4),
		tui.Modal("high_dlg", "High",
			tui.Input("").SetID("high_inp"),
		).Layer(tui.LayerDialog).ZIndex(10).Left(22).Top(2).Width(18).Height(5),
		tui.Portal(
			tui.LayerCritical,
			tui.Button("Dismiss", "toast_dismiss").SetID("toast_btn"),
		).SetID("toast").Left(22).Top(8).Width(16).Height(3).Border(true),
	).SetID("root")

	pilot := New(t,
		WithSize(44, 12),
		WithView(root),
		WithAction("base_click", func(*tui.Runtime, any) error { basePress.Add(100); return nil }),
		WithAction("low_click", func(*tui.Runtime, any) error { lowDlgClicks.Add(1); return nil }),
		WithAction("toast_dismiss", func(*tui.Runtime, any) error { toastClicks.Add(1); return nil }),
	)

	pilot.AssertFocus("high_inp")

	pilot.ClickAt(4, 1)
	pilot.Scroll("base_area", 3)
	if basePress.Load() != 0 || baseRelease.Load() != 0 || baseWheel.Load() != 0 {
		t.Fatalf("click-through to base under modal: press=%d release=%d wheel=%d",
			basePress.Load(), baseRelease.Load(), baseWheel.Load())
	}

	pilot.ClickAt(6, 8)
	if lowDlgClicks.Load() != 0 {
		t.Fatalf("click-through to lower modal: lowDlgClicks=%d", lowDlgClicks.Load())
	}

	pilot.Click("toast_btn")
	if toastClicks.Load() != 1 {
		t.Fatalf("critical toast click count = %d, want 1", toastClicks.Load())
	}
	pilot.AssertFocus("high_inp")

	var nonModalBaseClicks atomic.Int32
	nmRoot := tui.Box(
		tui.Button("BaseTarget", "nm_base").SetID("nm_base").Width(16).Height(3),
		tui.Portal(
			tui.LayerPopup,
			tui.Button("PopupBtn", "nm_popup").SetID("nm_popup"),
		).SetID("nm_pop").Left(20).Top(2).Width(16).Height(3).Border(true),
	).SetID("nm_root")

	nmPilot := New(t,
		WithSize(40, 8),
		WithView(nmRoot),
		WithAction("nm_base", func(*tui.Runtime, any) error { nonModalBaseClicks.Add(1); return nil }),
		WithAction("nm_popup", func(*tui.Runtime, any) error { popupClicks.Add(1); return nil }),
	)

	nmPilot.Click("nm_popup")
	if popupClicks.Load() != 1 {
		t.Fatalf("non-modal popup clicks = %d, want 1", popupClicks.Load())
	}
	nmPilot.Click("nm_base")
	if nonModalBaseClicks.Load() != 1 {
		t.Fatalf("expected non-modal overlay passthrough to base, got %d", nonModalBaseClicks.Load())
	}
}

func TestPilotLuaLayeredModalAndCriticalToast(t *testing.T) {
	const src = `
local ui = require("ui")
return {
	view = ui.box {
		id = "root",
		ui.button { id = "base_btn", text = "Base", on_click = "base_hit" },
		ui.overlay {
			id = "dlg",
			layer = "dialog",
			modal = true,
			backdrop = "dim",
			left = 14,
			top = 2,
			width = 22,
			height = 5,
			border = true,
			ui.input { id = "dlg_in" },
		},
		ui.overlay {
			id = "toast",
			layer = "critical",
			left = 14,
			top = 8,
			width = 22,
			height = 3,
			border = true,
			ui.button { id = "toast_btn", text = "Ack", on_click = "toast_hit" },
		},
	},
	actions = {
		base_hit = function()
			ui.set("base", (ui.get("base") or 0) + 1)
		end,
		toast_hit = function()
			ui.set("toast", (ui.get("toast") or 0) + 1)
			ui.patch("toast", { hidden = true })
		end,
	},
}
`
	pilot := New(t, WithSize(42, 12), WithSource(src))
	pilot.AssertFocus("dlg_in")
	pilot.ClickAt(2, 0)
	pilot.AssertFocus("dlg_in")
	pilot.AssertVisible("toast_btn")

	pilot.Click("toast_btn")
	pilot.AssertHidden("toast_btn")
	pilot.AssertFocus("dlg_in")
}

func TestLayerAndPortalSchemaValidation(t *testing.T) {
	if rt, err := tui.LoadView(tui.Box(tui.Text("x").Prop("layer", "invalid_layer")).SetID("root")); err == nil {
		rt.Close()
		t.Fatal("expected error for invalid layer")
	}
	if rt, err := tui.LoadView(tui.Box(tui.Text("x").Prop("portal", "yes")).SetID("root")); err == nil {
		rt.Close()
		t.Fatal("expected error for non-bool portal")
	}
	if rt, err := tui.Load(`local ui = require("ui"); return { view = ui.overlay { id = "o", layer = "nope" } }`); err == nil {
		rt.Close()
		t.Fatal("expected Lua validation error for invalid layer")
	}
}
