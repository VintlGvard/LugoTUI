package tuitest

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotCheckboxAndSwitchCommitOnce(t *testing.T) {
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.Column(
			tui.Checkbox("flag", "Согласие").SetID("flag").OnChange("change"),
			tui.Checkbox("", "blocked").SetID("disabled").Disabled(true).OnChange("change"),
			tui.Switch("mode", "Режим").SetID("mode").OnChange("change"),
		))},
		{"Lua", WithSource(`return {view=ui.column {
ui.checkbox {id="flag", bind="flag", label="Согласие", on_change="change"},
ui.checkbox {id="disabled", label="blocked", disabled=true, on_change="change"},
ui.switch {id="mode", bind="mode", label="Режим", on_change="change"},
}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			p := New(t, WithSize(26, 6), WithClock(tui.NewVirtualClock(time.Time{})), tc.view,
				WithState("flag", false), WithState("mode", false), WithHandlers(map[string]tui.ActionHandler{
					"change": func(rt *tui.Runtime, payload any) error {
						event := payload.(map[string]any)
						id, checked := event["id"].(string), event["value"].(bool)
						if rt.Bool(id) != checked {
							return errors.New("callback saw old state")
						}
						calls = append(calls, id)
						if id == "mode" && checked {
							if err := rt.Set("flag", false); err != nil {
								return err
							}
							return errors.New("mode rejected")
						}
						return nil
					},
				}))
			p.AssertContains("[ ] Согласие")
			p.Press("Space")
			p.AssertContains("[x] Согласие")
			p.ClickAt(0, 1)
			p.Press("Tab")
			if p.Focus() != "mode" {
				t.Fatalf("disabled control captured focus: %q", p.Focus())
			}
			p.Press("Enter")
			p.AssertContains("mode rejected")
			p.AssertContains("[off] Режим")
			p.AssertContains("[x] Согласие")
			p.ClickAt(0, 0)
			p.AssertContains("[ ] Согласие")
			if !reflect.DeepEqual(calls, []string{"flag", "mode", "flag"}) {
				t.Fatalf("change events = %v", calls)
			}
		})
	}
}
