package tuitest

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotCodeBlockGoLua(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	const clean = "var x = `界`\r\n// é\t👩‍💻\n0123456789abcdefghijklmnop\n"
	const raw = "\x1b]52;;hidden\x07" + clean
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.CodeBlock(raw, "go").SetID("code").ShowLineNumbers(true).HighlightLines(2).Key("F2", "recolor").Key("F3", "wrap"))},
		{"Lua", WithSource(`return {view=ui.code_block{id="code", language="go", show_line_numbers=true,
  keymap={F2="recolor",F3="wrap"}, highlight_lines={2}, text="\027]52;;hidden\007var x = ` + "`界`" + `\r\n// é\t👩‍💻\n0123456789abcdefghijklmnop\n"}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := tui.NewVirtualClock(time.Time{})
			clipboard := &fakeTestClipboard{}
			theme := tui.DefaultTheme()
			theme.SyntaxKeyword = "#123456"
			theme.SurfaceBackground = "#245060"
			handlers := map[string]tui.ActionHandler{
				"recolor": func(rt *tui.Runtime, _ any) error {
					updated := rt.Theme()
					updated.SyntaxKeyword = "#c0ffee"
					rt.SetTheme(updated)
					return nil
				},
				"wrap": func(rt *tui.Runtime, _ any) error { return rt.Patch("code", map[string]any{"soft_wrap": true}) },
			}
			p := New(t, WithSize(22, 5), WithClock(clock), WithClipboard(clipboard), WithReservedKeys(tui.AppReservedKeys()),
				WithTheme(theme), WithHandlers(handlers), tc.view)
			p.AssertContains("go")
			p.AssertContains("var x = `界`")
			keyword, _ := p.Cell(3, 1)
			plain, _ := p.Cell(7, 1)
			highlighted, _ := p.Cell(3, 2)
			if keyword.FG == plain.FG {
				t.Fatalf("syntax keyword not distinguished: keyword=%+v plain=%+v", keyword, plain)
			}
			if highlighted.BG == plain.BG || strings.Contains(p.Text(), "hidden") {
				t.Fatalf("line highlight or clean source failed: comment=%+v plain=%+v text=%q", highlighted, plain, p.Text())
			}
			p.Press("F2")
			if updated, _ := p.Cell(3, 1); updated.FG == keyword.FG || updated.Rune != 'v' {
				t.Fatalf("theme did not recolor token: %+v", updated)
			}
			p.Press("c")
			if got, err := clipboard.Read(); err != nil || got != clean {
				t.Fatalf("copy = %q, %v", got, err)
			}
			p.Drag(3, 1, 6, 1)
			p.Press("Ctrl+C")
			if got, err := clipboard.Read(); err != nil || got != "var" {
				t.Fatalf("selection copy = %q, %v", got, err)
			}
			p.Press("Right", "Right")
			if strings.Contains(p.Text(), "var x =") || !strings.Contains(p.Text(), "go") {
				t.Fatalf("horizontal scroll moved the header or not the content: %q", p.Text())
			}
			p.Press("F3")
			p.AssertContains("var x = `界`")
			p.Resize(1, 1)
			p.Resize(22, 5)
			p.Advance(20 * time.Millisecond)
			p.Press("c")
			if got, err := clipboard.Read(); err != nil || got != clean {
				t.Fatalf("copy after resize = %q, %v", got, err)
			}
		})
	}
}

func TestPilotCodeBlockHugeAndEmpty(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"huge", strings.Repeat("x", 1<<18) + "界\n" + strings.Repeat("// next\n", 5000)},
		{"empty", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clipboard := &fakeTestClipboard{}
			p := New(t, WithSize(14, 4), WithClock(tui.NewVirtualClock(time.Time{})), WithClipboard(clipboard),
				WithView(tui.CodeBlock(tc.text, "unsupported").SetID("code")))
			p.Press("End", "c")
			if got, err := clipboard.Read(); err != nil || got != tc.text {
				t.Fatalf("copy %d bytes, want %d, err %v", len(got), len(tc.text), err)
			}
			if tc.text != "" {
				p.AssertContains("// next")
			}
		})
	}
}
