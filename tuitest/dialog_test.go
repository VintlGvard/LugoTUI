package tuitest

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotNestedDialogsRestoreSafeDefault(t *testing.T) {
	goView := tui.Column(
		tui.Button("Open", "open").SetID("open"),
		tui.Dialog("outer", "Settings", tui.Text("Review settings"),
			tui.Button("Next", "next").SetID("next").AutoFocus(),
			tui.Button("Dismiss").SetID("dismiss").DialogCancel(),
		).Hidden(true),
		tui.ConfirmDialog("confirm", "Confirm changes", "Apply changes?", "apply", "cancel").Hidden(true),
	)
	luaView := `return { view = ui.column {
  ui.button {id="open", text="Open", on_click="open"},
  ui.dialog {id="outer", title="Settings", hidden=true, body=ui.text {text="Review settings"}, actions={
    ui.button {id="next", text="Next", on_click="next", auto_focus=true},
    ui.button {id="dismiss", text="Dismiss", dialog_cancel=true},
  }},
  ui.confirm_dialog {id="confirm", title="Confirm changes", text="Apply changes?", hidden=true,
    on_confirm="apply", on_cancel="cancel"},
}}`
	for _, fixture := range []struct {
		name string
		view Option
	}{{"Go", WithView(goView)}, {"Lua", WithSource(luaView)}} {
		t.Run(fixture.name, func(t *testing.T) {
			var applied, cancelled atomic.Int32
			visible := func(id string, show bool) tui.ActionHandler {
				return func(rt *tui.Runtime, _ any) error { return rt.Patch(id, map[string]any{"hidden": !show}) }
			}
			p := New(t, fixture.view, WithSize(46, 14), WithClock(tui.NewVirtualClock(time.Time{})),
				WithAction("open", visible("outer", true)), WithAction("next", visible("confirm", true)),
				WithAction("apply", func(rt *tui.Runtime, payload any) error {
					applied.Add(1)
					return visible("confirm", false)(rt, payload)
				}), WithAction("cancel", func(rt *tui.Runtime, payload any) error {
					cancelled.Add(1)
					return visible("confirm", false)(rt, payload)
				}))
			p.AssertFocus("open")
			p.Click("open")
			p.AssertFocus("next")
			p.Press("Shift+Tab")
			p.AssertFocus("dismiss")
			p.Press("Tab", "Enter")
			p.AssertContains("Apply changes?")
			p.AssertFocus("confirm/cancel")
			p.Advance(300 * time.Millisecond)
			p.Press("Enter")
			p.AssertFocus("next")
			if applied.Load() != 0 || cancelled.Load() != 1 {
				t.Fatalf("default activated the wrong action: apply=%d cancel=%d", applied.Load(), cancelled.Load())
			}
			p.Press("Enter")
			p.Resize(34, 10)
			p.Advance(300 * time.Millisecond)
			p.Click("confirm/confirm")
			p.AssertFocus("next")
			if applied.Load() != 1 {
				t.Fatalf("confirm calls=%d", applied.Load())
			}
			p.Press("Esc")
			p.AssertFocus("open")
		})
	}
}
