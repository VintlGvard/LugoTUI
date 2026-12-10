package tuitest

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotLuaScrollIntentClampsAndReservesScrollbar(t *testing.T) {
	p := New(t, WithSize(12, 4), WithSource(`
return {
  view = ui.box { ui.scroll { id='sc', width=8, height=3, show_scrollbar=true, overflow_x=true,
    ui.text { text='0123456789', height=1 }, ui.text { text='abcdefghij', height=1 },
    ui.text { text='klmnopqrst', height=1 }, ui.text { text='UVWXYZ0123', height=1 },
  } },
  actions = { corner=function() ui.scroll_to('sc', 100, 100) end },
}`))
	p.AssertContains("0123456")
	p.AssertNotContains("01234567")
	if err := p.Program().Send("corner", nil); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	if text := p.Text(); !strings.Contains(text, "defghij") || !strings.Contains(text, "XYZ0123") {
		t.Fatalf("offsets not clamped to last visible row and column:\n%s", text)
	}
}

func TestPilotStickyScrollDoesNotFollowUntilUserReturnsToBottom(t *testing.T) {
	p := New(t, WithSize(16, 5), WithViewFunc(func(rt *tui.Runtime) *tui.Node {
		rows := []string{"row1", "row2", "row3", "row4", "row5"}
		if rt.Bool("append1") {
			rows = append(rows, "row6")
		}
		if rt.Bool("append2") {
			rows = append(rows, "row7")
		}
		children := make([]*tui.Node, 0, len(rows))
		for _, row := range rows {
			children = append(children, tui.Text(row).Height(1))
		}
		return tui.Box(tui.Scroll(children...).SetID("sc").Height(3).StickyBottom(true))
	}))
	p.AssertContains("row5")
	p.Scroll("sc", -1)
	p.AssertContains("row1")
	if err := p.Program().Set("append1", true); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	p.AssertNotContains("row6")
	p.Press("end")
	p.AssertContains("row6")
	if err := p.Program().Set("append2", true); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	p.AssertContains("row7")
}
