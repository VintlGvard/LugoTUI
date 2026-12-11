package tuitest

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotW4Workbench(t *testing.T) {
	for _, name := range []string{"Go", "Lua"} {
		t.Run(name, func(t *testing.T) {
			opts := []Option{WithSize(60, 18), WithClock(tui.NewVirtualClock(time.Time{}))}
			if name == "Go" {
				opts = append(opts, workbenchView(), WithHandlers(workbenchActions()))
			} else {
				opts = append(opts, WithAppFile("../examples/workbench/app.lua"))
			}
			p := New(t, opts...)
			p.AssertFocus("draft")
			p.Paste("First é")
			p.Press("Shift+Enter")
			p.Paste("Second line")
			p.AssertContains("First é\nSecond line")
			p.Press("Enter")
			p.AssertContains("Draft submitted")

			p.Press("F2")
			p.AssertFocus("commands/commands")
			p.Advance(300 * time.Millisecond)
			p.Paste("Archive")
			p.Press("Enter")
			p.AssertFocus("commands/commands")
			p.Press("Ctrl+U")
			p.Paste("no-such-command")
			p.AssertContains("No matching commands")
			p.Press("Ctrl+U")
			p.Paste("F3")
			p.AssertContains("Edit profile")
			p.AssertGolden("w4_workbench_palette")
			p.Press("Enter")

			p.AssertFocus("save")
			p.Resize(40, 14)
			p.Press("Enter")
			p.AssertFocus("name")
			p.AssertContains("name: Required")
			p.AssertGolden("w4_workbench_invalid")
			p.Paste("Ada")
			p.Click("save")
			p.AssertContains("Profile saved")
			p.AssertFocus("draft")
		})
	}
}

func workbenchView() Option {
	profile := tui.Dialog("profile", "Profile", tui.Form(
		tui.Input("name", "Display name").SetID("name").Required(true),
		tui.FieldError("name"), tui.FormSummary(),
		tui.Row(tui.FormSubmit("Save").SetID("save").AutoFocus(), tui.FormCancel("Cancel").SetID("cancel")),
	).SetID("profile_form").OnSubmit("save_profile").OnCancel("close_profile")).Size(32, 11).Hidden(true).OnClose("close_profile")
	palette := tui.CommandPalette("commands",
		tui.NewKeyBinding([]string{"F3"}, "open_profile", "Edit profile").WithCategory("Account"),
		tui.NewKeyBinding([]string{"F4"}, "archive", "Archive draft").WithCategory("Drafts").WithEnabled(false),
	).Hidden(true).OnClose("close_palette")
	return WithView(tui.Column(
		tui.Text("F2 Commands | Enter Send"),
		tui.Textarea("draft", "Draft").SetID("draft").Height(3).AutoFocus().SubmitOnEnter(true).OnSubmit("send"),
		tui.Text("").SetID("status").Bind("status"), palette, profile,
	).Key("F2", "open_palette").Key("F3", "open_profile"))
}

func workbenchActions() map[string]tui.ActionHandler {
	show := func(rt *tui.Runtime, id string, visible bool) error {
		return rt.Patch(id, map[string]any{"hidden": !visible})
	}
	return map[string]tui.ActionHandler{
		"open_palette":  func(rt *tui.Runtime, _ any) error { return show(rt, "commands", true) },
		"close_palette": func(rt *tui.Runtime, _ any) error { return show(rt, "commands", false) },
		"close_profile": func(rt *tui.Runtime, _ any) error { return show(rt, "profile", false) },
		"open_profile": func(rt *tui.Runtime, _ any) error {
			if err := show(rt, "commands", false); err != nil {
				return err
			}
			return show(rt, "profile", true)
		},
		"save_profile": func(rt *tui.Runtime, _ any) error {
			if err := rt.Set("status", "Profile saved"); err != nil {
				return err
			}
			return show(rt, "profile", false)
		},
		"send": func(rt *tui.Runtime, _ any) error { return rt.Set("status", "Draft submitted") },
	}
}
