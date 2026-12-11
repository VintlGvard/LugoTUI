package tuitest

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotRichViewportGoLua(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	const link = "https://example.org/docs"
	const recolored = "A\x1b[32m界e\x1b[39m\u0301\t\x1b]8;;" + link + "\x1b\\\x1b[1m👩‍💻\x1b[22m\x1b]8;;\x1b\\z\nnext\nlast"
	doc, err := tui.NewStyledDocument(
		tui.StyledLine{Spans: []tui.StyledSpan{
			{Text: "A"}, {Text: "界e", Style: tui.NewStyle().FG("1")}, {Text: "\u0301\t"},
			{Text: "👩‍💻", Style: tui.NewStyle().Bold(true).URL(link)}, {Text: "z"},
		}},
		tui.StyledLine{Spans: []tui.StyledSpan{{Text: "next"}}},
		tui.StyledLine{Spans: []tui.StyledSpan{{Text: "last"}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.RichView(doc).SetID("rich").SoftWrap(true).
			Key("F1", "restyle").Key("F2", "append").Key("F3", "theme").Key("F4", "unwrap").Key("F6", "clear"))},
		{"Lua", WithSource(`
local colored = "A\027[32m界e\027[39ḿ\t\027]8;;https://example.org/docs\027\\\027[1m👩‍💻\027[22m\027]8;;\027\\z\nnext\nlast"
local initial = ui.styled_document {
  {spans={{text="A"},{text="界e",style={fg="1"}},{text="́\t"},
          {text="👩‍💻",style={bold=true,url="https://example.org/docs"}},{text="z"}}},
  {spans={{text="next"}}}, {spans={{text="last"}}}
}
return {
  view=ui.viewport{id="rich",document=initial,text="ignored",soft_wrap=true,
    keymap={F1="restyle",F2="append",F3="theme",F4="unwrap",F6="clear"}},
  actions={
    restyle=function() ui.patch("rich", {document=ui.parse_ansi(colored)}) end,
    append=function() ui.patch("rich", {document=ui.parse_ansi(colored.."\nnew tail")}) end,
    unwrap=function() ui.patch("rich", {soft_wrap=false}) end,
    clear=function() ui.patch("rich", {document=ui.styled_document {}}) end
  }
}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := tui.NewVirtualClock(time.Time{})
			clipboard := &fakeTestClipboard{}
			patchANSI := func(rt *tui.Runtime, ansi string) error {
				updated, err := tui.ParseANSI(ansi)
				if err != nil {
					return err
				}
				return rt.Patch("rich", map[string]any{"document": updated})
			}
			handlers := map[string]tui.ActionHandler{"theme": func(rt *tui.Runtime, _ any) error {
				theme := rt.Theme()
				theme.SelectionBackground = "#e2af33"
				rt.SetTheme(theme)
				return nil
			}}
			if tc.name == "Go" {
				handlers["restyle"] = func(rt *tui.Runtime, _ any) error { return patchANSI(rt, recolored) }
				handlers["append"] = func(rt *tui.Runtime, _ any) error { return patchANSI(rt, recolored+"\nnew tail") }
				handlers["unwrap"] = func(rt *tui.Runtime, _ any) error { return rt.Patch("rich", map[string]any{"soft_wrap": false}) }
				handlers["clear"] = func(rt *tui.Runtime, _ any) error {
					return rt.Patch("rich", map[string]any{"document": tui.StyledDocument{}})
				}
			}
			p := New(t, WithSize(8, 3), WithClock(clock), WithClipboard(clipboard),
				WithReservedKeys(tui.AppReservedKeys()), tc.view, WithHandlers(handlers))
			wide, _ := p.Cell(1, 0)
			combining, _ := p.Cell(3, 0)
			emoji, _ := p.Cell(0, 1)
			tab, _ := p.Cell(7, 0)
			if wide.Rune != '界' || wide.Width != 2 || combining.CombText != "\u0301" || combining.FG != wide.FG ||
				emoji.Rune != '👩' || emoji.Width != 2 || emoji.CombText != "‍💻" || emoji.Style != emoji.Style.Url(link) ||
				tab.Rune != ' ' || tab.Width != 1 {
				t.Fatalf("incorrect shaped cells for literal spans: %q", p.Text())
			}
			p.AssertGoldenStyled("rich_viewport")
			p.Press("F1")
			if green, _ := p.Cell(1, 0); green.FG == wide.FG || green.Rune != '界' {
				t.Fatalf("style-only update did not repaint: %+v", green)
			}
			p.Drag(1, 0, 2, 2)
			active := p.Selection()
			if active.Empty() {
				t.Fatalf("drag did not select rich text: %+v", active)
			}
			rangeBefore := active.Range
			before, _ := p.Cell(1, 0)
			p.Press("F2", "F3")
			after, _ := p.Cell(1, 0)
			if after.BG == before.BG {
				t.Fatalf("selection background did not follow the theme: before=%+v after=%+v selection=%+v", before, after, p.Selection())
			}
			p.Press("F4")
			p.Resize(12, 3)
			p.Advance(20 * time.Millisecond)
			if sel := p.Selection(); sel.Empty() || sel.Range != rangeBefore {
				t.Fatalf("append/theme/unwrap/resize changed the logical selection: %+v", sel)
			}
			p.Press("Ctrl+C")
			if got, err := clipboard.Read(); err != nil || got != "界é\t👩‍💻z\nne" {
				t.Fatalf("copied rich text = %q, %v", got, err)
			}
			p.Press("End")
			p.AssertContains("new tail")
			p.Press("F6")
			if strings.TrimSpace(p.Text()) != "" || p.Selection().Active {
				t.Fatalf("empty replacement retained content or selection: %q, %+v", p.Text(), p.Selection())
			}
		})
	}
}
