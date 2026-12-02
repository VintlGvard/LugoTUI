package tui_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func renderScreenText(screen tcell.SimulationScreen, w, h int) string {
	var out string
	for y := 0; y < h; y++ {
		line := make([]rune, w)
		for x := 0; x < w; x++ {
			r, _, _, _ := screen.GetContent(x, y)
			if r == 0 {
				r = ' '
			}
			line[x] = r
		}
		out += string(line) + "\n"
	}
	return out
}

func TestOracleParityModes(t *testing.T) {
	runMode := func(name string, build func() (*tui.Runtime, error)) (string, uint64, string) {
		t.Helper()
		r, err := build()
		if err != nil {
			t.Fatalf("%s load: %v", name, err)
		}
		defer r.Close()

		screen := tcell.NewSimulationScreen("UTF-8")
		if err := screen.Init(); err != nil {
			t.Fatalf("%s screen init: %v", name, err)
		}
		defer screen.Fini()
		screen.SetSize(30, 6)

		if err := r.SetFocus("btn"); err != nil {
			t.Fatalf("%s focus: %v", name, err)
		}
		if err := r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)); err != nil {
			t.Fatalf("%s key: %v", name, err)
		}
		r.Draw(screen, "")
		snapBytes, err := r.Snapshot()
		if err != nil {
			t.Fatalf("%s snapshot: %v", name, err)
		}
		var snap struct {
			Focus string         `json:"focus"`
			Model map[string]any `json:"model"`
		}
		if err := json.Unmarshal(snapBytes, &snap); err != nil {
			t.Fatalf("%s unmarshal: %v", name, err)
		}
		if snap.Focus != "btn" {
			t.Fatalf("%s focus=%q, want btn", name, snap.Focus)
		}
		return renderScreenText(screen, 30, 6), r.Revision(), fmt.Sprint(r.Int("count"))
	}

	viewFrame, viewRev, viewCount := runMode("reactive", func() (*tui.Runtime, error) {
		return tui.LoadViewFunc(func(rt *tui.Runtime) *tui.Node {
			return tui.Column(
				tui.Textf("count=%d", rt.Int("count")).SetID("lbl"),
				tui.Button("Inc").SetID("btn").OnClickDo(func() {
					_ = rt.AddInt("count", 1)
				}),
			).SetID("root")
		}, tui.WithState("count", 0))
	})

	retainedFrame, retainedRev, retainedCount := runMode("retained", func() (*tui.Runtime, error) {
		root := tui.Column(
			tui.Text("count=0").SetID("lbl"),
			tui.Button("Inc", "inc").SetID("btn"),
		).SetID("root")
		return tui.LoadView(root,
			tui.WithState("count", 0),
			tui.WithAction("inc", func(rt *tui.Runtime, _ any) error {
				if err := rt.AddInt("count", 1); err != nil {
					return err
				}
				return rt.Patch("lbl", map[string]any{"text": fmt.Sprintf("count=%d", rt.Int("count"))})
			}),
		)
	})

	luaFrame, luaRev, luaCount := runMode("lua", func() (*tui.Runtime, error) {
		return tui.Load(`
local ui = require('ui')
return {
  view = ui.column {
    id = 'root',
    ui.text { id = 'lbl', text = 'count=0' },
    ui.button { id = 'btn', text = 'Inc', on_click = 'inc' },
  },
  actions = {
    inc = function()
      local c = (ui.get('count') or 0) + 1
      ui.set('count', c)
      ui.patch('lbl', { text = 'count=' .. tostring(c) })
    end
  }
}`)
	})

	if viewCount != "1" || retainedCount != "1" || luaCount != "1" {
		t.Fatalf("count mismatch: reactive=%s retained=%s lua=%s", viewCount, retainedCount, luaCount)
	}
	if viewFrame != retainedFrame || retainedFrame != luaFrame {
		t.Fatalf("frame parity mismatch:\nreactive:\n%s\nretained:\n%s\nlua:\n%s", viewFrame, retainedFrame, luaFrame)
	}
	if viewRev == 0 || retainedRev == 0 || luaRev == 0 {
		t.Fatalf("unexpected zero revisions: %d %d %d", viewRev, retainedRev, luaRev)
	}
}

func TestOracleObserverReentryAfterActionCommit(t *testing.T) {
	var observerErr error
	r, err := tui.LoadViewFunc(func(rt *tui.Runtime) *tui.Node {
		return tui.Textf("%d:%d", rt.Int("count"), rt.Int("derived")).SetID("view_text")
	},
		tui.WithState("count", 0),
		tui.WithState("derived", 0),
		tui.WithAction("inc", func(rt *tui.Runtime, _ any) error {
			return rt.Set("count", 1)
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.AddStateObserver(func(key string, _, newVal any) {
		if key == "count" && newVal == 1 {
			observerErr = r.Set("derived", 10)
		}
	})
	if err := r.Action("inc", nil); err != nil {
		t.Fatal(err)
	}
	if observerErr != nil {
		t.Fatalf("observer Set failed: %v", observerErr)
	}
	if got := r.Node("view_text").Props["text"]; got != "1:10" {
		t.Fatalf("observer Set inside Action did not reconcile view: got %v, want 1:10", got)
	}
}

func TestOracleAtomicUpdateInsideAction(t *testing.T) {
	r, err := tui.LoadView(tui.Text("ok").SetID("t"),
		tui.WithState("a", 1),
		tui.WithAction("partial", func(rt *tui.Runtime, _ any) error {
			_ = rt.Update(map[string]any{
				"a": 2,
				"":  3,
			})
			return nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Action("partial", nil); err != nil {
		t.Fatal(err)
	}
	if got := r.Int("a"); got != 1 {
		t.Fatalf("expected atomic Update rollback inside Action, got a=%d", got)
	}
}
