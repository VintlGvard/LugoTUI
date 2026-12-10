package runtime

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestActivationGuardTaskOpenRequiresPaintAndResetsOnRemount(t *testing.T) {
	r, err := LoadNode(widgets.Box(widgets.Modal("dlg", "Approval",
		widgets.Button("Approve", "approve").SetID("approve"),
	).Hidden(true).GuardActivation(true)), nil, map[string]GoActionFunc{
		"open": func(rt *Runtime, _ map[string]any) error {
			return rt.Patch("dlg", map[string]any{"hidden": false})
		},
		"approve": func(rt *Runtime, _ map[string]any) error { return rt.Set("approved", true) },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	s := newScreenSpy(t, 30, 12)
	clock := core.NewVirtualClock(time.Unix(0, 0))
	r.SetClock(clock)
	if _, err := r.StartTask("open", func(context.Context) (map[string]any, error) { return nil, nil }); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-r.TaskResults():
		if err := r.HandleTask(result); err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("task result not delivered")
	}
	enter := tcell.NewEventKey(tcell.KeyEnter, 0, 0)
	esc := tcell.NewEventKey(tcell.KeyEscape, 0, 0)
	assertBlocked := func() {
		t.Helper()
		if err := r.Key(enter); err != nil || r.Bool("approved", false) {
			t.Fatalf("unexpected approval: %v", err)
		}
	}
	clock.Advance(time.Second)
	if err := r.Layout(30, 12); err != nil {
		t.Fatal(err)
	}
	assertBlocked()
	r.Draw(s, "")
	if err := r.Key(enter); err != nil || !r.Bool("approved", false) {
		t.Fatalf("approval after both prerequisites: %v", err)
	}
	if err := r.Key(esc); err != nil {
		t.Fatal(err)
	}
	if err := r.Set("approved", false); err != nil {
		t.Fatal(err)
	}
	if err := r.Action("open", nil); err != nil {
		t.Fatal(err)
	}
	r.Draw(s, "")
	assertBlocked()
	if err := r.Key(esc); err != nil || r.ActiveModalID() != "" {
		t.Fatalf("Esc during guard: modal=%q err=%v", r.ActiveModalID(), err)
	}
}

func TestActivationGuardMountedBeforeInitialDraw(t *testing.T) {
	called := 0
	r, err := LoadNode(widgets.Box(widgets.Modal("dlg", "Approval",
		widgets.Button("Approve").OnClickDo(func() { called++ }),
	).Absolute(4, 2).Size(24, 8).GuardActivation(true).ArmDelay(100)), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	s := newScreenSpy(t, 80, 24)
	clock := core.NewVirtualClock(time.Time{})
	r.SetClock(clock)
	r.Draw(s, "")
	clock.Advance(100 * time.Millisecond)
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err != nil || called != 1 {
		t.Fatalf("calls=%d err=%v stack=%+v", called, err, r.focusStack)
	}
}

func TestLuaBackdropTransactionRollbackAndRetry(t *testing.T) {
	r, err := Load(`
local ui = require("ui")
return {
  view = ui.box {
    ui.panel { id = "dlg", modal = true, position = "absolute", left = 5, top = 2,
      width = 10, height = 5, close_on_backdrop = true,
      on_backdrop_click = "backdrop", on_close = "close",
      ui.button { id = "inside", text = "Inside" },
    },
  },
  actions = {
    backdrop = function(e) ui.set("backdrop_reason", e.reason) end,
    close = function(e)
      if not ui.get("allow", false) then error("refused") end
      ui.set("closed_id", e.id)
      ui.patch(e.id, { hidden = true })
    end,
  },
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	click := func() error {
		t.Helper()
		if err := r.Layout(30, 12); err != nil {
			t.Fatal(err)
		}
		if err := r.Mouse(tcell.NewEventMouse(0, 0, tcell.ButtonPrimary, 0)); err != nil {
			t.Fatal(err)
		}
		return r.Mouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	}
	if err := click(); err == nil || r.String("backdrop_reason", "") != "" || r.ActiveModalID() != "dlg" {
		t.Fatalf("failed close did not roll back: %v", err)
	}
	if err := r.Set("allow", true); err != nil {
		t.Fatal(err)
	}
	if err := click(); err != nil || r.String("backdrop_reason", "") != "backdrop" ||
		r.String("closed_id", "") != "dlg" || r.ActiveModalID() != "" {
		t.Fatalf("backdrop retry did not close: %v", err)
	}
}

func TestBackdropPressSurvivesRollbackButNotModalRemount(t *testing.T) {
	called := 0
	r, err := LoadNode(widgets.Box(widgets.Modal("dlg", "Backdrop").
		Absolute(5, 2).Size(10, 5).OnBackdropClickDo(func() { called++ })), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	mouse := func(button tcell.ButtonMask) {
		t.Helper()
		if err := r.Layout(30, 12); err != nil {
			t.Fatal(err)
		}
		if err := r.Mouse(tcell.NewEventMouse(0, 0, button, 0)); err != nil {
			t.Fatal(err)
		}
	}
	mouse(tcell.ButtonPrimary)
	abort := errors.New("abort")
	if err := r.Batch(func() error {
		if err := r.Patch("dlg", map[string]any{"hidden": true}); err != nil {
			return err
		}
		return abort
	}); !errors.Is(err, abort) {
		t.Fatal(err)
	}
	mouse(tcell.ButtonNone)
	mouse(tcell.ButtonPrimary)
	for _, hidden := range []bool{true, false} {
		if err := r.Patch("dlg", map[string]any{"hidden": hidden}); err != nil {
			t.Fatal(err)
		}
	}
	mouse(tcell.ButtonNone)
	if called != 1 || r.ActiveModalID() != "dlg" {
		t.Fatalf("backdrop callback count=%d, modal=%q", called, r.ActiveModalID())
	}
}
