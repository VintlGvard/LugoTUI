package tuitest

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotCommandPaletteFiltersBindingsAndRestoresFocus(t *testing.T) {
	src := `return { view=ui.column {
  ui.button {id="open", text="Open", on_click="open"},
  ui.text {id="result", bind="result"},
  ui.command_palette {id="palette", hidden=true, keys={
    ui.key {keys={"Ctrl+S"}, help="Write report", action="save", category="File"},
    ui.key {keys={"Ctrl+L"}, help="Locked entry", action="locked", category="File", enabled=false},
    ui.key {keys={"F8"}, help="Not installed", action="missing", category="Tools"},
  }},
}, actions={
  open=function() ui.patch("palette", {hidden=false}) end,
  save=function() ui.set("result", "Write complete"); ui.patch("palette", {hidden=true}) end,
  locked=function() ui.set("result", "Unexpected activation") end,
}}`
	p := New(t, WithSource(src), WithSize(64, 17), WithClock(tui.NewVirtualClock(time.Time{})))
	p.Click("open")
	p.AssertFocus("palette/commands")
	p.Advance(300 * time.Millisecond)
	p.AssertContains("File")
	p.AssertContains("Ctrl+S")
	p.Paste("locked")
	p.Press("Enter")
	p.AssertFocus("palette/commands")
	p.AssertNotContains("Unexpected activation")
	p.Press("Ctrl+U")
	p.Paste("missing")
	p.Press("Enter")
	p.AssertFocus("palette/commands")
	p.Press("Esc")
	p.AssertFocus("open")
	p.Click("open")
	p.Advance(300 * time.Millisecond)
	p.Press("Ctrl+U")
	p.Paste("Ctrl+S")
	p.Press("Enter")
	p.AssertFocus("open")
	p.AssertContains("Write complete")
}

func TestPilotCommandPaletteUsesGoBindingMetadata(t *testing.T) {
	view := tui.Column(tui.Button("Open", "open").SetID("open"), tui.Text("").Bind("result"),
		tui.CommandPalette("palette", tui.NewKeyBinding(nil, "refresh", "Refresh items").WithCategory("Tools")).Hidden(true))
	p := New(t, WithView(view), WithSize(54, 16), WithClock(tui.NewVirtualClock(time.Time{})),
		WithAction("open", func(rt *tui.Runtime, _ any) error { return rt.Patch("palette", map[string]any{"hidden": false}) }),
		WithAction("refresh", func(rt *tui.Runtime, _ any) error { return rt.Set("result", "Refreshed") }))
	p.Click("open")
	p.Advance(300 * time.Millisecond)
	p.AssertContains("Tools")
	p.Paste("refresh")
	p.Press("Enter")
	p.Press("Esc")
	p.AssertFocus("open")
	p.AssertContains("Refreshed")
}
