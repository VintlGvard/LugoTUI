package tuitest

import (
	"errors"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotFormValidatesFieldsAndSubmitsOrCancels(t *testing.T) {
	goView := tui.Form(
		tui.Input("name").SetID("name").Required(true),
		tui.FieldError("name"),
		tui.Input("password").SetID("password").Echo("password").ValidationPattern("^ok").Prop("validation_error", "never-show-private"),
		tui.FieldError("password"),
		tui.FormSummary(),
		tui.FormSubmit("Save").SetID("save"),
		tui.FormCancel("Cancel").SetID("cancel"),
		tui.Text("").Bind("result"),
	).SetID("form").OnSubmit("save").OnCancel("cancel")
	lua := `return {view=ui.form {id="form",on_submit="save",on_cancel="cancel",
  ui.input {id="name",bind="name",required=true},
  ui.text {field_error="name"},
  ui.input {id="password",bind="password",echo="password",validation_pattern="^ok",validation_error="never-show-private"},
  ui.text {field_error="password"},
  ui.text {form_summary=true},
  ui.button {id="save",text="Save",form_action="submit"},
  ui.button {id="cancel",text="Cancel",form_action="cancel"},
  ui.text {bind="result"},
}}`
	for _, tc := range []struct {
		name string
		view Option
	}{{"Go", WithView(goView)}, {"Lua", WithSource(lua)}} {
		t.Run(tc.name, func(t *testing.T) {
			p := New(t, tc.view, WithSize(36, 12), WithClock(tui.NewVirtualClock(time.Time{})),
				WithState("password", "never-show-password"), WithHandlers(map[string]tui.ActionHandler{
					"save": func(rt *tui.Runtime, payload any) error {
						event := payload.(map[string]any)
						if len(event) != 1 || event["id"] != "form" || rt.String("name") != "Ada" {
							return errors.New("bad form callback")
						}
						return rt.Set("result", "Saved")
					},
					"cancel": func(rt *tui.Runtime, _ any) error { return rt.Set("result", "Cancelled") },
				}))
			p.AssertFocus("name")
			p.Press("Tab")
			p.Press("Tab")
			p.Press("Enter")
			p.AssertFocus("name")
			p.AssertContains("name: Required")
			p.AssertContains("password: Invalid value")
			p.AssertNotContains("never-show")
			p.Paste("Ada")
			p.Press("Tab")
			p.Press("Tab")
			p.Press("Tab")
			p.Press("Enter")
			p.AssertContains("Cancelled")
			p.AssertNotContains("Invalid value")
			p.AssertFocus("cancel")
			p.Press("Shift+Tab")
			p.Press("Shift+Tab")
			p.AssertFocus("password")
			p.Press("Ctrl+A")
			p.Paste("ok-key")
			p.AssertContains("******")
			p.Click("save")
			p.AssertContains("Saved")
			p.AssertNotContains("ok-key")
		})
	}
}

func TestPilotFormLuaAsyncValidationUsesCurrentRevision(t *testing.T) {
	p := New(t, WithSize(34, 10), WithClock(tui.NewVirtualClock(time.Time{})), WithState("secret", "hidden-data"), WithSource(`
local ticket
return {view=ui.form {id="form",
  ui.input {id="login",bind="login"},
  ui.input {id="secret",bind="secret",echo="password"},
  ui.text {form_summary=true}, ui.text {bind="result"},
}, actions={
  begin=function() ticket=ui.begin_form_validation("form") end,
  complete=function()
    local applied=ui.apply_form_validation("form",ticket,{login="Unavailable",secret="hidden-data is rejected"})
    ui.set("result",applied and "Applied" or "Stale")
  end,
  clear=function() assert(ui.apply_form_validation("form",ticket,{})) end,
}}`))
	send := func(action string) {
		t.Helper()
		if err := p.Program().Send(action, nil); err != nil {
			t.Fatal(err)
		}
		p.Drain()
	}
	send("begin")
	p.Advance(time.Second)
	p.Type("é")
	send("complete")
	p.AssertContains("Stale")
	p.AssertNotContains("Unavailable")
	p.Press("Tab")
	send("begin")
	p.Advance(time.Second)
	send("complete")
	p.AssertFocus("login")
	p.AssertContains("Applied")
	p.AssertContains("login: Unavailable")
	p.AssertContains("secret: Invalid value")
	p.AssertNotContains("hidden-data")
	send("begin")
	send("clear")
	p.AssertNotContains("Unavailable")
}
