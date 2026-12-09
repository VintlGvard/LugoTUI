package tui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

type w1GateSpyScreen struct {
	tcell.SimulationScreen
	cursorVisible bool
	cursorX       int
	cursorY       int
	cursorStyle   tcell.CursorStyle
}

func newW1GateSpy(t *testing.T, w, h int) *w1GateSpyScreen {
	t.Helper()
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(w, h)
	t.Cleanup(sim.Fini)
	return &w1GateSpyScreen{SimulationScreen: sim}
}

func (s *w1GateSpyScreen) ShowCursor(x, y int) {
	s.cursorVisible = true
	s.cursorX, s.cursorY = x, y
	s.SimulationScreen.ShowCursor(x, y)
}

func (s *w1GateSpyScreen) HideCursor() {
	s.cursorVisible = false
	s.cursorX, s.cursorY = -1, -1
	s.SimulationScreen.HideCursor()
}

func (s *w1GateSpyScreen) SetCursorStyle(cs tcell.CursorStyle, c ...tcell.Color) {
	s.cursorStyle = cs
	s.SimulationScreen.SetCursorStyle(cs, c...)
}

type legacyCanvasFixture struct {
	prints []string
}

func (f *legacyCanvasFixture) Width() int                             { return 12 }
func (f *legacyCanvasFixture) Height() int                            { return 4 }
func (f *legacyCanvasFixture) Bounds() tui.Rect                       { return tui.Rect{W: 12, H: 4} }
func (f *legacyCanvasFixture) SetCell(int, int, rune, ...tcell.Style) {}
func (f *legacyCanvasFixture) Print(_ int, _ int, s string, _ ...tcell.Style) {
	f.prints = append(f.prints, s)
}
func (f *legacyCanvasFixture) Printf(int, int, tcell.Style, string, ...any) {}
func (f *legacyCanvasFixture) Fill(tui.Rect, rune, ...tcell.Style)          {}
func (f *legacyCanvasFixture) LineH(int, int, int, rune, ...tcell.Style)    {}
func (f *legacyCanvasFixture) LineV(int, int, int, rune, ...tcell.Style)    {}
func (f *legacyCanvasFixture) IsFocused() bool                              { return false }

func TestW1RenderStyleGraphemeBackdropCursorGoldenGate(t *testing.T) {
	scr := newW1GateSpy(t, 28, 10)
	surf := tui.NewSurface(6, 2)
	surf.Print(0, 0, "界A", tcell.StyleDefault.Foreground(tcell.NewRGBColor(240, 120, 60)).Bold(true))
	if cc, ok := any(surf).(tui.ClusterCanvas); ok {
		cc.SetCluster(0, 1, "👩‍💻", tcell.StyleDefault.Foreground(tcell.NewRGBColor(80, 200, 120)))
	}

	richStyle := tui.NewStyle().
		FG("#ff5500").
		BG("#112233").
		Bold(true).
		Dim(true).
		Italic(true).
		UnderlineStyle(tui.UnderlineCurly).
		UnderlineColor("#00ff00").
		StrikeThrough(true).
		Reverse(true).
		URL("https://example.com/w1")

	modalOpen := false
	buildView := func(r *tui.Runtime) *tui.Node {
		return tui.Box(
			tui.Column(
				tui.Text("STYLED").SetID("styled").Style(richStyle).Height(1),
				tui.Box(tui.Text("SIDE").Height(1)).SetID("side_box").Border(tui.BorderLeft()).Height(1),
				tui.Custom(func(c tui.Canvas) {
					surf.Blit(c, 0, 0)
					if cur, ok := c.(tui.CursorCanvas); ok {
						cur.SetCursor(2, 0)
						cur.SetCursorStyle(tui.CursorBar)
					}
				}).SetID("surface_host").Focusable(true).Size(8, 2),
			).SetID("main_col"),
			tui.If(modalOpen, tui.Modal("dlg", "Confirm",
				tui.Text("OK").SetID("dlg_ok").FG("#ffffff").BG("#1a1b26").Height(1),
			).Backdrop("scrim").Inset(2, 4, 2, 4).ZIndex(10)),
		).SetID("root")
	}
	rt, err := tui.LoadViewFunc(buildView, tui.WithTheme(tui.TokyoNightTheme()))
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	if err := rt.SetFocus("surface_host"); err != nil {
		t.Fatal(err)
	}
	rt.Draw(scr, "")

	mc, _, st, _ := scr.GetContent(0, 0)
	if mc != 'S' {
		t.Fatalf("expected 'S' at (0,0), got %q", mc)
	}
	fg, bg, attrs := st.Decompose()
	if fg != tcell.NewRGBColor(0xff, 0x55, 0x00) || bg != tcell.NewRGBColor(0x11, 0x22, 0x33) {
		t.Fatalf("unexpected styled RGB: fg=%v bg=%v", fg, bg)
	}
	wantAttrs := tcell.AttrBold | tcell.AttrDim | tcell.AttrItalic | tcell.AttrUnderline | tcell.AttrStrikeThrough | tcell.AttrReverse
	if attrs&wantAttrs != wantAttrs {
		t.Fatalf("missing style attrs: got=%v want=%v", attrs, wantAttrs)
	}
	if st.GetUnderlineStyle() != tcell.UnderlineStyleCurly || st.GetUnderlineColor() != tcell.NewRGBColor(0x00, 0xff, 0x00) {
		t.Fatalf("unexpected underline style=%v color=%v", st.GetUnderlineStyle(), st.GetUnderlineColor())
	}

	bLeft, _, _, _ := scr.GetContent(0, 1)
	bText, _, _, _ := scr.GetContent(1, 1)
	if bLeft != '│' || bText != 'S' {
		t.Fatalf("expected one-sided left border row ('│','S'), got (%q,%q)", bLeft, bText)
	}

	wRune, _, _, _ := scr.GetContent(0, 2)
	aRune, _, _, _ := scr.GetContent(2, 2)
	zRune, zComb, _, _ := scr.GetContent(0, 3)
	if wRune != '界' || aRune != 'A' || zRune != '👩' || len(zComb) == 0 {
		t.Fatalf("unexpected blitted surface cells: wide=%q A=%q zwj=(%q,%v)", wRune, aRune, zRune, zComb)
	}
	if !scr.cursorVisible || scr.cursorX != 2 || scr.cursorY != 2 || scr.cursorStyle != tcell.CursorStyleBlinkingBar {
		t.Fatalf("unexpected hardware cursor: vis=%v (%d,%d) style=%v", scr.cursorVisible, scr.cursorX, scr.cursorY, scr.cursorStyle)
	}

	modalOpen = true
	if err := rt.ReconcileTree(buildView(rt)); err != nil {
		t.Fatal(err)
	}
	rt.Draw(scr, "")
	if scr.cursorVisible {
		t.Fatal("background focused custom cursor must hide when modal opens")
	}
	_, _, dimmedSt, _ := scr.GetContent(0, 0)
	dimmedFg, _, _ := dimmedSt.Decompose()
	if dimmedFg == fg {
		t.Fatalf("expected row 0 fg dimmed behind scrim modal, still %v", dimmedFg)
	}
	dlgNode := rt.Node("dlg_ok")
	dlgC, _, dlgSt, _ := scr.GetContent(dlgNode.Rect.X, dlgNode.Rect.Y)
	dlgFg, _, _ := dlgSt.Decompose()
	if dlgC != 'O' || dlgFg != tcell.GetColor("#ffffff") {
		t.Fatalf("modal content must remain un-dimmed: ch=%q fg=%v", dlgC, dlgFg)
	}

	var legacy tui.Canvas = &legacyCanvasFixture{}
	legacy.Print(0, 0, "v041-compat")
	if _, ok := legacy.(tui.CursorCanvas); ok {
		t.Fatal("legacy 10-method Canvas should not implement CursorCanvas")
	}

	for _, tc := range []struct {
		name string
		prof tui.CapabilityProfile
		want func(tcell.Color) bool
	}{
		{"truecolor", tui.CapabilityProfile{Known: true, Colors: 1 << 24, TrueColor: true}, func(c tcell.Color) bool { return c == tcell.NewRGBColor(0xff, 0x80, 0x00) }},
		{"256color", tui.CapabilityProfile{Known: true, Colors: 256}, func(c tcell.Color) bool { return c.Valid() && !c.IsRGB() }},
		{"16color", tui.CapabilityProfile{Known: true, Colors: 16}, func(c tcell.Color) bool { return c.Valid() && !c.IsRGB() }},
		{"nocolor", tui.CapabilityProfile{Known: true, NoColor: true}, func(c tcell.Color) bool { return c == tcell.ColorDefault }},
		{"unknown", tui.UnknownCapabilities(), func(c tcell.Color) bool { return c.Valid() && !c.IsRGB() }},
	} {
		got := tui.ResolveColor("#ff8000", tc.prof)
		if !tc.want(got) {
			t.Fatalf("profile %s ResolveColor(#ff8000) = %v (%s)", tc.name, got, fmt.Sprintf("%#v", tc.prof))
		}
	}

	if !strings.Contains(screenContent(scr), "Confirm") {
		t.Fatalf("expected modal title Confirm on screen:\n%s", screenContent(scr))
	}
}
