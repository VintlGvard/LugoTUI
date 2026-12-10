package tuitest

import (
	"reflect"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotTabsFocusAndOverflow(t *testing.T) {
	goView := tui.Tabs(
		tui.Tab("alpha", "Alpha", tui.Input("name", "Alpha field").SetID("alpha-field")),
		tui.Tab("locked", "Locked", tui.Text("Disabled body")).Disabled(true),
		tui.Tab("beta", "Бета 𠮷", tui.Input("token", "Beta field").SetID("beta-field")),
	).SetID("tabs").Bind("active").OnChange("changed").Key("F7", "alpha")
	luaView := `return {view=ui.tabs {id="tabs",bind="active",axis="vertical",on_change="changed",keymap={F7="alpha"},
  ui.box {id="alpha",label="Alpha",ui.input {id="alpha-field",bind="name",placeholder="Alpha field"}},
  ui.box {id="locked",label="Locked",disabled=true,ui.text {text="Disabled body"}},
  ui.box {id="beta",label="Бета 𠮷",ui.input {id="beta-field",bind="token",placeholder="Beta field"}}
}}`
	for _, tc := range []struct {
		name, next string
		view       Option
	}{{"Go", "Right", WithView(goView)}, {"Lua", "Down", WithSource(luaView)}} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []string
			p := New(t, tc.view, WithSize(25, 4), WithClock(tui.NewVirtualClock(time.Time{})), WithHandlers(map[string]tui.ActionHandler{
				"changed": func(_ *tui.Runtime, payload any) error {
					changes = append(changes, payload.(map[string]any)["value"].(string))
					return nil
				},
				"alpha": func(r *tui.Runtime, _ any) error { return r.Set("active", "alpha") },
			}))
			p.AssertFocus("tabs")
			p.AssertContains("Alpha field")
			p.AssertNotContains("Beta field")
			p.Press(tc.next)
			p.AssertFocus("tabs")
			p.AssertContains("Beta field")
			p.AssertNotContains("Disabled body")
			p.Press("Tab")
			p.AssertFocus("beta-field")
			p.Press("F7")
			p.AssertFocus("alpha-field")
			p.AssertNotContains("Beta field")
			if !reflect.DeepEqual(changes, []string{"beta"}) {
				t.Fatalf("changes = %v", changes)
			}
			p.Resize(48, 5)
			if tc.name == "Go" {
				p.ClickAt(22, 0)
			} else {
				p.ClickAt(5, 2)
			}
			p.AssertContains("Beta field")
		})
	}
}
