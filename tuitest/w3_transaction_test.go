package tuitest

import (
	"sync/atomic"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotDeferredFocusGoViewFuncAndBatch(t *testing.T) {
	var renderCount atomic.Int32
	pilot := New(t,
		WithSize(50, 14),
		WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			renderCount.Add(1)
			children := []*tui.Node{
				tui.Button("Open", "open").SetID("open_btn"),
				tui.Button("OpenBatch", "open_batch").SetID("batch_btn"),
				tui.Text(rt.String("summary", "idle")).SetID("summary"),
			}
			if rt.Bool("open") {
				children = append(children,
					tui.Modal(
						"dlg",
						"Dialog",
						tui.Column(
							tui.Input("").SetID("dlg_first").Bind("first"),
							tui.Input("").SetID("dlg_target").Bind("target"),
							tui.Button("Close", "close").SetID("close_btn"),
						).SetID("dlg_col"),
					),
				)
			}
			return tui.Column(children...).SetID("root")
		}),
		WithInitialData(map[string]any{"open": false, "summary": "idle"}),
		WithAction("open", func(rt *tui.Runtime, _ any) error {
			if err := rt.Set("open", true); err != nil {
				return err
			}
			return rt.SetFocus("dlg_target")
		}),
		WithAction("open_batch", func(rt *tui.Runtime, _ any) error {
			return rt.Batch(func() error {
				if err := rt.Set("open", true); err != nil {
					return err
				}
				if err := rt.Set("summary", "batched"); err != nil {
					return err
				}
				return rt.SetFocus("dlg_target")
			})
		}),
		WithAction("close", func(rt *tui.Runtime, _ any) error {
			return rt.Set("open", false)
		}),
	)

	pilot.AssertFocus("open_btn")
	pilot.Click("open_btn")
	pilot.AssertFocus("dlg_target")
	pilot.Type("hello")
	pilot.AssertContains("hello")

	pilot.Click("close_btn")
	pilot.AssertFocus("open_btn")

	beforeRenders := renderCount.Load()
	pilot.Click("batch_btn")
	pilot.AssertFocus("dlg_target")
	pilot.AssertContains("batched")
	if got := renderCount.Load() - beforeRenders; got != 1 {
		t.Fatalf("expected 1 ViewFunc render for open_batch, got %d", got)
	}
}

func TestPilotDeferredFocusLuaModal(t *testing.T) {
	const src = `
local ui = require("ui")
return {
	view = ui.column {
		id = "root",
		ui.button { id = "open_btn", text = "Open", on_click = "open" },
		ui.overlay {
			id = "dlg",
			modal = true,
			hidden = true,
			ui.input { id = "dlg_first" },
			ui.input { id = "dlg_target" },
			ui.button { id = "close_btn", text = "Close", on_click = "close" },
		},
	},
	actions = {
		open = function()
			ui.patch("dlg", { hidden = false })
			ui.focus("dlg_target")
		end,
		close = function()
			ui.patch("dlg", { hidden = true })
		end,
	},
}
`
	pilot := New(t, WithSize(50, 14), WithSource(src))
	pilot.AssertFocus("open_btn")
	pilot.Click("open_btn")
	pilot.AssertFocus("dlg_target")
	pilot.Type("lua-ok")
	pilot.AssertContains("lua-ok")
	pilot.Click("close_btn")
	pilot.AssertFocus("open_btn")
}
