package tuitest

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotViewportCopiesLogicalLinesAcrossWrapAndAppend(t *testing.T) {
	const initial = "A界é🙂tail\r\nnext line\nrest"
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.Viewport("", tui.HighlightSpan{Start: 2, End: 3}).SetID("vp").
			Bind("body").SoftWrap(true).Key("F1", "append").Key("F2", "replace"))},
		{"Lua", WithSource(`return {view=ui.viewport{id="vp",bind="body",soft_wrap=true,
			highlights={{start=2,["end"]=3}},keymap={F1="append",F2="replace"}}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clip := &fakeTestClipboard{}
			p := New(t, WithSize(8, 4), WithClock(tui.NewVirtualClock(time.Time{})),
				WithState("body", initial), WithClipboard(clip), WithReservedKeys(tui.AppReservedKeys()),
				tc.view, WithHandlers(map[string]tui.ActionHandler{
					"append":  func(rt *tui.Runtime, _ any) error { return rt.Set("body", initial+" more\nlast") },
					"replace": func(rt *tui.Runtime, _ any) error { return rt.Set("body", "different source") },
				}))
			first, _ := p.Cell(0, 0)
			wide, _ := p.Cell(1, 0)
			plain, _ := p.Cell(4, 0)
			if wide.Rune != '界' || wide.Width != 2 || first.Style == wide.Style {
				t.Fatalf("legacy highlight or wide glyph lost: %q", p.Line(0))
			}
			p.Drag(2, 0, 3, 2)
			selection := p.Selection()
			if selection.Empty() || selection.NodeID != "vp" {
				t.Fatalf("expected Viewport selection: %+v", selection)
			}
			if after, _ := p.Cell(4, 0); after.Style == plain.Style {
				t.Fatal("selection not painted across the highlighted range")
			}
			p.Press("F1")
			p.Resize(12, 4)
			if got := p.Selection(); got.Empty() || got.Range != selection.Range {
				t.Fatalf("append/reflow changed logical selection: %+v -> %+v", selection, got)
			}
			p.Press("Ctrl+C")
			if got, err := clip.Read(); err != nil || got != "界é🙂tail\nnex" {
				t.Fatalf("copy inserted visual wraps or split a glyph: %q, %v", got, err)
			}
			p.Press("F2")
			if p.Selection().Active {
				t.Fatal("replacement kept a stale selection")
			}
		})
	}
}

func TestPilotViewportRetainsScrollAnchorAndResumesFollowing(t *testing.T) {
	const initial = "prefix00abcdefgh\nsecond00mnop\nThird\nFourth\nFifth"
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.Viewport("").SetID("vp").Bind("body").SoftWrap(true).
			StickyBottom(true).ShowScrollbar(true).Key("F1", "append").Key("F2", "jump"))},
		{"Lua", WithSource(`return {actions={jump=function() ui.scroll_to("vp", 0) end},
			view=ui.viewport{id="vp",bind="body",soft_wrap=true,sticky_bottom=true,
			show_scrollbar=true,keymap={F1="append",F2="jump"}}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handlers := map[string]tui.ActionHandler{"append": func(rt *tui.Runtime, _ any) error {
				return rt.Set("body", rt.String("body")+"\nTail")
			}}
			if tc.name == "Go" {
				handlers["jump"] = func(rt *tui.Runtime, _ any) error { return rt.ScrollTo("vp", 0) }
			}
			p := New(t, WithSize(9, 2), WithClock(tui.NewVirtualClock(time.Time{})),
				WithState("body", initial), tc.view, WithHandlers(handlers))
			p.AssertContains("Fifth")
			if rail, _ := p.Cell(8, 1); rail.Rune != '┃' {
				t.Fatalf("sticky scrollbar thumb: %+v", rail)
			}
			p.Press("F2", "Down")
			if !strings.HasPrefix(p.Line(0), "abcdefgh") {
				t.Fatalf("scroll_to or old navigation did not position wrapped row: %q", p.Text())
			}
			p.Press("F1")
			p.Resize(5, 2)
			if !strings.HasPrefix(p.Line(0), "abcd") {
				t.Fatalf("append and resize moved the reading position: %q", p.Text())
			}
			p.Press("End", "F1")
			if !strings.HasPrefix(p.Line(0), "Tail") || !strings.HasPrefix(p.Line(1), "Tail") {
				t.Fatalf("reaching bottom did not resume follow: %q", p.Text())
			}
		})
	}
}

func TestPilotViewportHorizontalScrollAndSelectionOptOut(t *testing.T) {
	p := New(t, WithSize(6, 2), WithView(tui.Viewport("A界BCD\nmid\nlast\nend").SetID("vp").
		ShowScrollbar(true).ScrollX(1).Selectable(false)))
	if cell, _ := p.Cell(0, 0); cell.Rune != '界' || cell.Width != 2 {
		t.Fatalf("horizontal offset split a glyph: %+v", cell)
	}
	p.Press("Home")
	for _, expected := range []struct {
		x int
		r rune
	}{{0, 'A'}, {1, '界'}, {3, 'B'}, {4, 'C'}} {
		if cell, _ := p.Cell(expected.x, 0); cell.Rune != expected.r {
			t.Fatalf("home did not reset horizontal offset: cell %d = %q", expected.x, cell.Rune)
		}
	}
	p.Drag(0, 0, 2, 1)
	if p.Selection().Active {
		t.Fatal("selectable=false did not opt out")
	}
	p.ClickAt(5, 1)
	p.AssertContains("end")
}
