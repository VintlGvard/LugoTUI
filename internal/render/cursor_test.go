package render

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type cursorSpyScreen struct {
	tcell.Screen
	visible    bool
	x, y       int
	style      tcell.CursorStyle
	styleCalls int
	showCalls  int
	hideCalls  int
}

func newCursorSpy(t *testing.T, w, h int) *cursorSpyScreen {
	t.Helper()
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(w, h)
	t.Cleanup(sim.Fini)
	return &cursorSpyScreen{Screen: sim}
}

func (s *cursorSpyScreen) ShowCursor(x, y int) {
	s.visible = true
	s.x, s.y = x, y
	s.showCalls++
	s.Screen.ShowCursor(x, y)
}

func (s *cursorSpyScreen) HideCursor() {
	s.visible = false
	s.x, s.y = -1, -1
	s.hideCalls++
	s.Screen.HideCursor()
}

func (s *cursorSpyScreen) SetCursorStyle(cs tcell.CursorStyle, c ...tcell.Color) {
	s.style = cs
	s.styleCalls++
	s.Screen.SetCursorStyle(cs, c...)
}

func TestHardwareCursorOwnershipClipModalAndStyles(t *testing.T) {
	spy := newCursorSpy(t, 20, 8)
	var cb CellBuffer

	unfocused := widgets.Custom(func(c terminal.Canvas) {
		if cc, ok := c.(terminal.CursorCanvas); ok {
			cc.SetCursor(1, 1)
			cc.SetCursorStyle(core.CursorBar)
		}
	}).SetID("c_unfocused").Padding(1).Size(8, 4)

	focused := widgets.Custom(func(c terminal.Canvas) {
		if cc, ok := c.(terminal.CursorCanvas); ok {
			cc.SetCursor(2, 1)
			cc.SetCursorStyle(core.CursorBar)
		}
	}).SetID("c_focused").Padding(1).Size(8, 4)

	root := widgets.Column(unfocused, focused).SetID("root")
	layout.Layout(root, 20, 8)
	ctx := widgets.Context{
		Root:  root,
		Focus: "c_focused",
		Theme: core.DefaultTheme(),
		Capabilities: terminal.CapabilityProfile{
			Known:       true,
			Colors:      1 << 24,
			TrueColor:   true,
			CursorStyle: true,
		},
	}
	Draw(&ctx, &cb, spy, 20, 8, "")
	if !spy.visible || spy.x != 3 || spy.y != 6 {
		t.Fatalf("expected focused custom cursor at (3,6), got visible=%v (%d,%d)", spy.visible, spy.x, spy.y)
	}
	if spy.style != tcell.CursorStyleBlinkingBar {
		t.Fatalf("expected blinking bar cursor style, got %v", spy.style)
	}

	ctx.Focus = "other"
	Draw(&ctx, &cb, spy, 20, 8, "")
	if spy.visible {
		t.Fatalf("expected cursor hidden on blur, got (%d,%d)", spy.x, spy.y)
	}
	if spy.style != tcell.CursorStyleDefault {
		t.Fatalf("expected cursor style reset on blur, got %v", spy.style)
	}

	clippedCustom := widgets.Custom(func(c terminal.Canvas) {
		if cc, ok := c.(terminal.CursorCanvas); ok {
			cc.SetCursor(10, 0)
		}
	}).SetID("c_clip").Size(4, 2)
	rootClip := widgets.Column(clippedCustom).SetID("root")
	layout.Layout(rootClip, 20, 8)
	ctx.Root = rootClip
	ctx.Focus = "c_clip"
	Draw(&ctx, &cb, spy, 20, 8, "")
	if spy.visible {
		t.Fatalf("out-of-clip cursor must not be shown, got (%d,%d)", spy.x, spy.y)
	}

	bgEditor := widgets.Custom(func(c terminal.Canvas) {
		if cc, ok := c.(terminal.CursorCanvas); ok {
			cc.SetCursor(0, 0)
		}
	}).SetID("bg_custom").Size(6, 2)
	modal := widgets.Modal("m1", "Modal", widgets.Text("no cursor")).Inset(1, 2, 1, 2)
	rootModal := widgets.Box(bgEditor, modal).SetID("root")
	layout.Layout(rootModal, 20, 8)
	ctx.Root = rootModal
	ctx.Focus = "bg_custom"
	Draw(&ctx, &cb, spy, 20, 8, "")
	if spy.visible {
		t.Fatal("background node outside active modal scope must not own hardware cursor")
	}

	noStyleSpy := newCursorSpy(t, 20, 4)
	var cbNoStyle CellBuffer
	styledCur := widgets.Cursor().SetID("cur").Mode("static").CursorStyle(core.CursorUnderline).Size(2, 1)
	rootCur := widgets.Column(styledCur).SetID("root")
	layout.Layout(rootCur, 20, 4)
	ctxNoCap := widgets.Context{
		Root:  rootCur,
		Focus: "cur",
		State: map[string]*state.WidgetState{},
		Theme: core.DefaultTheme(),
		Capabilities: terminal.CapabilityProfile{
			Known:       true,
			Colors:      256,
			CursorStyle: false,
		},
	}
	Draw(&ctxNoCap, &cbNoStyle, noStyleSpy, 20, 4, "")
	if !noStyleSpy.visible || noStyleSpy.styleCalls != 0 {
		t.Fatalf("expected cursor visible without SetCursorStyle when CursorStyle=false, visible=%v styleCalls=%d", noStyleSpy.visible, noStyleSpy.styleCalls)
	}

	var ledger terminal.SessionLedger
	exitSpy := newCursorSpy(t, 10, 4)
	exitSpy.SetCursorStyle(tcell.CursorStyleBlinkingBlock)
	ledger.Restore(exitSpy)
	if exitSpy.style != tcell.CursorStyleDefault || exitSpy.visible {
		t.Fatalf("SessionLedger.Restore must reset cursor style and hide cursor: style=%v visible=%v", exitSpy.style, exitSpy.visible)
	}
}
