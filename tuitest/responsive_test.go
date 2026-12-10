package tuitest

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotResponsiveReadsInitialViewportAndRendersOncePerSize(t *testing.T) {
	var renders, builds atomic.Int32
	p := New(t, WithSize(96, 20), WithViewFunc(func(r *tui.Runtime) *tui.Node {
		renders.Add(1)
		w, h := r.ViewportSize()
		return tui.Column(tui.Text(fmt.Sprintf("%s %dx%d", r.Breakpoint(), w, h)), r.Memo("editor", func() *tui.Node {
			builds.Add(1)
			return tui.Input("value").SetID("editor").AutoFocus(true)
		}))
	}))
	p.AssertContains("lg 96x20")
	if renders.Load() != 1 {
		t.Fatalf("initial viewport rendered %d times, want one", renders.Load())
	}
	p.AssertFocus("editor")
	p.Type("saved")
	beforeResize := renders.Load()
	p.Resize(48, 20)
	p.AssertContains("sm 48x20")
	p.Resize(48, 20)
	p.Advance(time.Second)
	if got := renders.Load(); got != beforeResize+1 {
		t.Fatalf("first resize and duplicate rendered %d times, want one", got-beforeResize)
	}
	p.Resize(48, 24)
	p.AssertContains("sm 48x24")
	p.AssertContains("saved")
	p.AssertFocus("editor")
	if renders.Load() != beforeResize+2 || builds.Load() != 1 {
		t.Fatalf("renders = %d, memo builds = %d", renders.Load(), builds.Load())
	}
}

func TestPilotResponsiveUnboundTextareaAndExplicitHeight(t *testing.T) {
	p := New(t, WithSize(24, 10), WithView(tui.Column(
		tui.Row(tui.Column(tui.Textarea("").SetID("auto").Text("abc").AutoHeight(true).MaxHeight(4)).Width(5)),
		tui.Textarea("").SetID("fixed").Text("1\n2\n3").AutoHeight(true).Height(2),
	)))
	assertLayoutBounds(t, p, "auto", tui.Rect{W: 5, H: 1})
	p.Press("Ctrl+A")
	p.Paste("界界界界界")
	assertLayoutBounds(t, p, "auto", tui.Rect{W: 5, H: 3})
	assertLayoutBounds(t, p, "fixed", tui.Rect{Y: 3, W: 24, H: 2})
}

func TestPilotLuaViewportInitialInlineAndLiveInAction(t *testing.T) {
	p := New(t, WithSize(125, 20), WithInline(8), WithSource(`
local w,h = ui.viewport_size()
return {
  view=ui.column{
    ui.text{text=ui.breakpoint() .. " " .. w .. "x" .. h},
    ui.button{id="query",text="query",on_click="measure"},
    ui.text{id="live",text="unqueried"}},
  actions={measure=function()
    local w,h = ui.viewport_size()
    ui.patch("live", {text=ui.breakpoint() .. " " .. w .. "x" .. h})
  end}
}`))
	p.AssertContains("xl 125x8")
	p.Resize(70, 6)
	p.AssertContains("xl 125x8")
	p.Click("query")
	p.AssertContains("md 70x6")
}

func TestPilotResponsiveCenterAndTextareaActualLines(t *testing.T) {
	views := map[string]Option{
		"Go": WithView(tui.Column(tui.Textarea("body").SetID("editor").AutoHeight(true).MinHeight(2).MaxHeight(4).Prop("prompt", "> "),
			tui.Text("tail").SetID("tail")).MaxWidth(10).AlignSelf("center")),
		"Lua": WithSource(`return {view=ui.column{id="root",max_width=10,align_self="center",
  ui.textarea{id="editor",bind="body",auto_height=true,min_height=2,max_height=4,prompt="> "},
  ui.text{id="tail",text="tail"}}}`),
	}
	for name, view := range views {
		t.Run(name, func(t *testing.T) {
			p := New(t, WithSize(24, 10), WithState("body", "12345678界90abcde\nlast"), view)
			assertLayoutBounds(t, p, "editor", tui.Rect{X: 7, W: 10, H: 4})
			assertLayoutBounds(t, p, "tail", tui.Rect{X: 7, Y: 4, W: 10, H: 1})
			p.Press("Ctrl+A")
			p.Paste("x")
			assertLayoutBounds(t, p, "editor", tui.Rect{X: 7, W: 10, H: 2})
			assertLayoutBounds(t, p, "tail", tui.Rect{X: 7, Y: 2, W: 10, H: 1})
			p.Press("Ctrl+A")
			p.Paste("界界界界界界界")
			p.AssertContains("界界界界")
			p.Resize(6, 10)
			assertLayoutBounds(t, p, "editor", tui.Rect{W: 6, H: 4})
			p.AssertFocus("editor")
		})
	}
}
