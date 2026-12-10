package tuitest_test

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/VintlGvard/LugoTUI/tuitest"
)

func TestPilotVirtualListAnchorsAcrossChanges(t *testing.T) {
	rows := []any{
		map[string]any{"id": "a", "text": "A\na more"},
		map[string]any{"id": "b", "text": "Б界 e\u0301👩‍💻 middle text"},
		map[string]any{"id": "c", "text": "C\nc more"},
		map[string]any{"id": "d", "text": "D\nd more"},
		map[string]any{"id": "e", "text": "E\ne more"},
	}
	for _, mode := range []string{"Go", "Lua"} {
		t.Run(mode, func(t *testing.T) {
			var activated []string
			var opts []tuitest.Option
			if mode == "Go" {
				root := tui.VirtualList(0).SetID("items").Source("rows").EstimateHeight(2).
					Key("F7", "jump").OnSelect("pick")
				opts = append(opts, tuitest.WithView(root), tuitest.WithHandlers(map[string]tui.ActionHandler{
					"jump": func(rt *tui.Runtime, _ any) error { return rt.ScrollToIndex("items", 1) },
				}))
			} else {
				opts = append(opts, tuitest.WithSource(`
local ui = require("ui")
return {view = ui.virtual_list {id="items", source="rows", estimate_height=2,
  keymap={F7="jump"}, on_select="pick", render_item=function(i, width, item)
    return ui.text {text=item.text, wrap="word"}
  end}, actions={jump=function() ui.scroll_to_index("items", 2) end}}
`))
			}
			opts = append(opts, tuitest.WithSize(16, 5), tuitest.WithState("rows", rows),
				tuitest.WithHandlers(map[string]tui.ActionHandler{"pick": func(_ *tui.Runtime, event any) error {
					activated = append(activated, event.(map[string]any)["item_id"].(string))
					return nil
				}}))
			p := tuitest.New(t, opts...)
			p.Press("F7")
			p.Advance(10 * time.Millisecond)
			assertVirtualTop(t, p, "Б界")
			p.ClickAt(0, 0)
			updated := append([]any{map[string]any{"id": "prepended", "text": "new\nnew line"},
				map[string]any{"id": "a", "text": "A\nmore\nmore\nmore"}}, rows[1:]...)
			if err := p.Program().Set("rows", updated); err != nil {
				t.Fatal(err)
			}
			p.Drain()
			assertVirtualTop(t, p, "Б界")
			p.Resize(12, 5)
			assertVirtualTop(t, p, "Б界")
			p.Press("Enter")
			if strings.Join(activated, ",") != "b,b" {
				t.Fatalf("activation after prepend/resize = %v", activated)
			}
			if err := p.Program().Set("rows", []any{}); err != nil {
				t.Fatal(err)
			}
			p.Drain()
			p.Press("Enter")
			p.AssertContains("No items")
			p.AssertFocus("items")
			if len(activated) != 2 {
				t.Fatalf("empty list activated a row: %v", activated)
			}
		})
	}
}

func TestPilotVirtualListFollowsOnlyAtBottom(t *testing.T) {
	for _, mode := range []string{"Go", "Lua"} {
		t.Run(mode, func(t *testing.T) {
			var opt tuitest.Option
			if mode == "Go" {
				opt = tuitest.WithView(tui.VirtualList(0).SetID("items").Source("rows").
					ItemHeight(1).StickyBottom(true).ShowScrollbar(true).Overscan(1))
			} else {
				opt = tuitest.WithSource(`local ui = require("ui")
return {view=ui.virtual_list {id="items", source="rows", item_height=1,
  sticky_bottom=true, show_scrollbar=true, overscan=1}}`)
			}
			rows := []any{"a", "b", "c", "d", "e", "f"}
			p := tuitest.New(t, opt, tuitest.WithSize(16, 3), tuitest.WithState("rows", rows))
			appendRow := func(label string) {
				t.Helper()
				rows = append(rows, label)
				if err := p.Program().Set("rows", rows); err != nil {
					t.Fatal(err)
				}
				p.Advance(10 * time.Millisecond)
			}
			assertVirtualTop(t, p, "d")
			appendRow("g")
			assertVirtualTop(t, p, "e")
			p.ScrollAt(0, 0, -1)
			assertVirtualTop(t, p, "b")
			appendRow("h")
			assertVirtualTop(t, p, "b")
			p.ClickAt(15, 2)
			assertVirtualTop(t, p, "f")
			appendRow("i")
			assertVirtualTop(t, p, "g")
			p.Press("End")
			p.Press("PgUp")
			assertVirtualTop(t, p, "d")
			p.AssertFocus("items")
		})
	}
}

func TestPilotVirtualListTemplateIsReadOnly(t *testing.T) {
	p := tuitest.New(t, tuitest.WithSize(32, 8), tuitest.WithSource(`
local ui = require("ui")
local invocations = 0
return {view=ui.column {
  ui.virtual_list {id="items", height=4, count=3, item_height=1, render_item=function(i, width)
    invocations = invocations + 1
    if i == 3 then ui.set("message", "leaked") end
    return ui.text {text="item " .. i .. " call " .. invocations .. " width " .. width}
  end},
  ui.text {bind="message"},
}}`), tuitest.WithState("message", "unchanged"))
	p.AssertContains("item 1 call 1 width 32")
	p.AssertContains("item 2 call 1 width 32")
	p.AssertContains("Item unavailable")
	p.AssertContains("unchanged")
	p.AssertNotContains("leaked")
	p.Resize(28, 8)
	p.AssertContains("item 1 call 1 width 28")
	p.AssertContains("unchanged")
}

func TestPilotVirtualListTemplateTimeoutDoesNotPoisonActions(t *testing.T) {
	p := tuitest.New(t, tuitest.WithSize(32, 8), tuitest.WithSource(`
local ui = require("ui")
return {view=ui.column {
  ui.virtual_list {id="items", height=3, count=2, item_height=1, keymap={F7="ready"},
    render_item=function(i)
      if i == 2 then while true do end end
      return ui.text {text="working row"}
    end},
  ui.text {bind="message"},
}, actions={ready=function() ui.set("message", "normal action works") end}}`))
	p.AssertContains("working row")
	p.AssertContains("Item unavailable")
	p.Press("F7")
	p.AssertContains("normal action works")
}

func TestPilotVirtualListLuaLargeItemsAndSource(t *testing.T) {
	for _, source := range []bool{false, true} {
		name := "inline"
		if source {
			name = "source"
		}
		t.Run(name, func(t *testing.T) {
			items, initial := `items=rows,`, ""
			if source {
				items = `source="rows",`
				initial = `ui.set("rows", rows)`
			}
			p := tuitest.New(t, tuitest.WithSize(24, 4), tuitest.WithSource(`
local ui = require("ui")
local rows = {}
for i = 1, 50000 do rows[i] = "row" end
rows[50000] = "row fifty thousand"
`+initial+`
return {view=ui.virtual_list {id="items", `+items+` item_height=1}}
`))
			p.Press("End")
			p.AssertContains("row fifty thousand")
		})
	}
}

func assertVirtualTop(t *testing.T, p *tuitest.Pilot, prefix string) {
	t.Helper()
	if !strings.HasPrefix(p.Line(0), prefix) {
		t.Fatalf("top = %q, want prefix %q\n%s", p.Line(0), prefix, p.Text())
	}
}
