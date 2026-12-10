package tuitest

import (
	"reflect"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotRadioKeepsChoiceByValue(t *testing.T) {
	for _, tc := range []struct {
		name string
		view Option
		key  string
	}{
		{"Go", WithView(tui.RadioGroup("plan", tui.ChoiceOption{Value: "basic"}, tui.ChoiceOption{Value: "locked", Disabled: true}, tui.ChoiceOption{Value: "pro", Label: "Профи"}).SetID("radio").OnChange("changed").Key("F7", "external")), "Right"},
		{"Lua", WithSource(`return { view=ui.radio_group {
id="radio", bind="plan", axis="vertical", options={"basic",{value="locked",disabled=true},{value="pro",label="Профи"}},
on_change="changed", keymap={F7="external"},
}}`), "Down"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []string
			p := New(t, tc.view, WithSize(38, 4), WithClock(tui.NewVirtualClock(time.Time{})), WithState("plan", "basic"), WithHandlers(map[string]tui.ActionHandler{
				"changed": func(_ *tui.Runtime, payload any) error {
					changes = append(changes, payload.(map[string]any)["value"].(string))
					return nil
				},
				"external": func(rt *tui.Runtime, _ any) error { return rt.Set("plan", "invalid") },
			}))
			p.AssertContains("(*) basic")
			p.Press(tc.key)
			p.AssertContains("(*) Профи")
			p.Press("F7")
			p.AssertContains("( ) Профи")
			p.ClickAt(0, 0)
			p.AssertContains("(*) basic")
			if !reflect.DeepEqual(changes, []string{"pro", "basic"}) {
				t.Fatalf("change events = %v", changes)
			}
		})
	}
}
