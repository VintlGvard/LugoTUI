package runtime

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func TestLuaAppearanceReloadAndPrecedence(t *testing.T) {
	source := `
local ui = require("ui")
local appearance = { theme = { foreground = "aqua", background = "black" },
  styles = { card = { fg = "yellow", bg = "navy", bold = true, italic = true } } }
return { api_version = 1, theme = appearance.theme, styles = appearance.styles,
  view = ui.column{ ui.input{ id = "editor", bind = "draft" },
    ui.text{ id = "card", text = "Card", style = "card", fg = "red", bold = false } },
  actions = { recolor = function() ui.patch("card", { style = "card", fg = "green" }) end,
    bad = function() ui.set("draft", "bad"); ui.patch("card", { style = "absent" }) end },
}`
	r, err := Load(source)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Set("draft", "界"); err != nil {
		t.Fatal(err)
	}
	if err := r.SetFocus("editor"); err != nil {
		t.Fatal(err)
	}
	checkStyle := func(rt *Runtime, fg, bg string) {
		t.Helper()
		style := core.StyleFromProps(rt.Nodes["card"].Props)
		if got, _ := style.Foreground(); got != fg {
			t.Errorf("foreground = %q, want %q", got, fg)
		}
		if got, _ := style.Background(); got != bg {
			t.Errorf("background = %q, want %q", got, bg)
		}
		if bold, has := style.IsBold(); bold || !has {
			t.Errorf("explicit false lost: bold=%v set=%v", bold, has)
		}
	}
	if resolved := core.ResolveThemeTokens(r.Theme); resolved.MutedForeground != "aqua" {
		t.Fatalf("theme fallback = %q", resolved.MutedForeground)
	}
	checkStyle(r, "red", "navy")
	if err := r.Action("recolor", nil); err != nil {
		t.Fatal(err)
	}
	checkStyle(r, "green", "navy")
	revision := r.Revision
	if err := r.Action("bad", nil); err == nil || !strings.Contains(err.Error(), `unknown style "absent"`) {
		t.Fatalf("missing style error = %v", err)
	}
	if r.Revision != revision || r.Data["draft"] != "界" || r.Focus != "editor" {
		t.Fatal("invalid update changed the committed state")
	}
	if bad, err := r.Reload(strings.ReplaceAll(source, `"navy"`, `"no-such-color"`)); err == nil {
		bad.Close()
		t.Fatal("invalid reload accepted")
	}
	checkStyle(r, "green", "navy")
	next, err := r.Reload(strings.ReplaceAll(strings.ReplaceAll(source, `"navy"`, `"blue"`), `"aqua"`, `"white"`))
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if next.Theme.Foreground != "white" || next.Data["draft"] != "界" || next.Focus != "editor" {
		t.Fatal("valid reload did not publish the new theme with retained state")
	}
	checkStyle(next, "red", "blue")
	legacy, err := next.Reload(`return {view = {type = "text", text = "legacy"}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer legacy.Close()
	if legacy.Theme.Foreground == "white" {
		t.Fatal("removed declaration left a stale theme")
	}
}

func TestLuaAppearanceRejectsInvalidDeclarations(t *testing.T) {
	for _, spec := range []string{
		`theme = false`,
		`theme = { typo = "red" }`,
		`theme = { scrim_alpha = 1.1 }`,
		`theme = { foreground = {} }`,
		`styles = { card = { underline_style = "bad" } }`,
		`styles = { card = { bold = "yes" } }`,
		`styles = { [1] = {} }`,
	} {
		t.Run(spec, func(t *testing.T) {
			if r, err := Load(`return {view = {type = "text"}, ` + spec + `}`); err == nil {
				r.Close()
				t.Fatal("invalid declaration accepted")
			}
		})
	}
}
