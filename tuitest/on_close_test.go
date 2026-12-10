package tuitest

import (
	"sync/atomic"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotOnCloseDoInViewFuncAndEscRestore(t *testing.T) {
	var closed atomic.Int32
	pilot := New(t,
		WithSize(44, 12),
		WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			children := []*tui.Node{
				tui.Input("").SetID("base_a"),
				tui.Input("").SetID("base_b"),
			}
			if rt.Bool("open") {
				children = append(children,
					tui.Modal("dlg", "Edit",
						tui.Input("").SetID("dlg_in"),
					).Layer(tui.LayerDialog).OnCloseDo(func() {
						closed.Add(1)
						_ = rt.Set("open", false)
					}),
				)
			}
			return tui.Box(children...).SetID("root")
		}),
		WithInitialData(map[string]any{"open": false}),
		WithAction("open_dlg", func(rt *tui.Runtime, _ any) error {
			return rt.Set("open", true)
		}),
	)

	pilot.Press("tab")
	pilot.AssertFocus("base_b")

	if err := pilot.Program().Send("open_dlg", nil); err != nil {
		t.Fatal(err)
	}
	pilot.Drain()
	pilot.AssertFocus("dlg_in")

	pilot.Press("esc")
	pilot.AssertFocus("base_b")
	if closed.Load() != 1 {
		t.Fatalf("OnCloseDo called %d times, want 1", closed.Load())
	}
	if err := pilot.Program().Set("tick", 1); err != nil {
		t.Fatal(err)
	}
	pilot.Drain()
	pilot.AssertFocus("base_b")
}
