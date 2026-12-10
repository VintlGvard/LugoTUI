package tuitest

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func TestPilotMaskedEditorCopyAndDiagnostics(t *testing.T) {
	const secret = "private-Мир界é👩‍💻"
	const diagnostic = "masked editor: operation failed"
	views := map[string]Option{
		"Go": WithView(tui.Input("draft").SetID("edit").Echo("password").OnChangeTextErr(func(value string) error {
			return errors.New(value)
		}).OnSubmitTextErr(func(value string) error {
			return errors.New(value)
		})),
		"Lua": WithSource(`local function fail(e) error(e.value) end
			return {view=ui.input{id='edit',bind='draft',echo='password',on_change='fail',on_submit='fail'},actions={fail=fail}}`),
	}
	for name, view := range views {
		t.Run(name, func(t *testing.T) {
			clip := &fakeTestClipboard{text: "sentinel"}
			p := New(t, WithSize(62, 5), WithClipboard(clip), WithCopyOnSelect(true), WithReservedKeys(tui.AppReservedKeys()),
				WithClock(tui.NewVirtualClock(time.Unix(1, 0))), WithState("draft", secret), view)
			if got := strings.TrimSpace(p.Line(0)); got != "**************" {
				t.Fatalf("mask should occupy one cell per grapheme, got %q", got)
			}
			p.Drag(1, 0, 5, 0)
			selected, ok := p.Cell(2, 0)
			if !ok || selected.Rune != '*' || selected.Attrs&tcell.AttrReverse == 0 {
				t.Fatalf("selection should paint the mask, got %+v", selected)
			}
			p.Press("Ctrl+C Ctrl+X Ctrl+A Ctrl+C")
			if got, err := clip.Read(); err != nil || got != "sentinel" {
				t.Fatalf("masked editor changed clipboard: %q, %v", got, err)
			}
			p.Press("Enter")
			p.AssertContains(diagnostic)
			if strings.Contains(p.Text(), "private-") {
				t.Fatal("submit failure exposed input value")
			}
			p.Press("End")
			if c, _ := p.Cell(2, 0); c.Attrs&tcell.AttrReverse != 0 {
				t.Fatal("End at the current position should collapse selection")
			}
			p.Paste("!")
			p.AssertContains(diagnostic)
			if got := strings.TrimSpace(p.Line(0)); got != "***************" {
				t.Fatalf("change failure did not keep the edit masked: %q", got)
			}
			p.Advance(600 * time.Millisecond)
			if strings.Contains(p.Text(), "private-") {
				t.Fatal("change failure exposed input value")
			}
		})
	}
}

func TestPilotMaskedEditorIntrinsicWidth(t *testing.T) {
	for mode, want := range map[string]int{"password": 4, "none": 0} {
		t.Run(mode, func(t *testing.T) {
			for _, value := range []string{"ab", "界👩‍💻"} {
				p := New(t, WithSize(20, 5), WithView(tui.Row(
					tui.Input("").SetID("edit").Echo(mode).Prop("echo_character", "界").Text(value),
					tui.Text("after").SetID("sibling"),
				)))
				rect, ok := p.Bounds("sibling")
				if !ok || rect.X != want {
					t.Fatalf("sibling starts at %d, want %d for the mask", rect.X, want)
				}
				p.Close()
			}
		})
	}
}
