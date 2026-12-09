package tui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func TestCustomCanvasWidgetDrawing(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(30, 10)

	var drawnW, drawnH int
	var focusedInPaint bool

	view := func(st *tui.Runtime) *tui.Node {
		return tui.Column(
			tui.Custom(func(c tui.Canvas) {
				drawnW = c.Width()
				drawnH = c.Height()
				focusedInPaint = c.IsFocused()
				c.Fill(tui.Rect{X: 0, Y: 0, W: c.Width(), H: c.Height()}, '.')
				c.LineH(1, 0, 10, '=')
				c.LineV(0, 0, 5, '|')
				c.Print(2, 2, "CUSTOM")
			}).SetID("canvas_node").Focusable(true).Grow(1),
		)
	}

	rt, err := tui.LoadViewFunc(view)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	rt.Draw(screen, "")
	content := screenContent(screen)

	if drawnW != 30 || drawnH != 10 {
		t.Fatalf("expected canvas size 30x10, got %dx%d", drawnW, drawnH)
	}
	if !strings.Contains(content, "CUSTOM") {
		t.Fatalf("expected canvas content to contain 'CUSTOM', got:\n%s", content)
	}
	if !strings.Contains(content, "|==========") {
		t.Fatalf("expected horizontal line, got:\n%s", content)
	}
	if !focusedInPaint {
		t.Fatalf("expected canvas node with Focusable(true) to be focused")
	}
}

func TestBorderStylesAndColors(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(20, 6)

	pRounded := tui.Panel("Round", tui.Text("Hi")).
		Border("rounded").
		BorderFG("cyan").
		TitleFG("yellow")

	rt1, err := tui.LoadView(pRounded)
	if err != nil {
		t.Fatal(err)
	}
	defer rt1.Close()
	rt1.Draw(screen, "")
	content1 := screenContent(screen)
	if !strings.Contains(content1, "╭") || !strings.Contains(content1, "╰") {
		t.Fatalf("expected rounded corners '╭' and '╰', got:\n%s", content1)
	}

	pDouble := tui.Panel("Double", tui.Text("Hi")).Border("double")
	rt2, err := tui.LoadView(pDouble)
	if err != nil {
		t.Fatal(err)
	}
	defer rt2.Close()
	rt2.Draw(screen, "")
	content2 := screenContent(screen)
	if !strings.Contains(content2, "╔") || !strings.Contains(content2, "╚") {
		t.Fatalf("expected double corners '╔' and '╚', got:\n%s", content2)
	}

	pThick := tui.Panel("Thick", tui.Text("Hi")).Border("thick")
	rt3, err := tui.LoadView(pThick)
	if err != nil {
		t.Fatal(err)
	}
	defer rt3.Close()
	rt3.Draw(screen, "")
	content3 := screenContent(screen)
	if !strings.Contains(content3, "┏") || !strings.Contains(content3, "┗") {
		t.Fatalf("expected thick corners '┏' and '┗', got:\n%s", content3)
	}

	pASCII := tui.Panel("ASCII", tui.Text("Hi")).Border("ascii")
	rt4, err := tui.LoadView(pASCII)
	if err != nil {
		t.Fatal(err)
	}
	defer rt4.Close()
	rt4.Draw(screen, "")
	content4 := screenContent(screen)
	if !strings.Contains(content4, "+-") {
		t.Fatalf("expected ascii border '+-', got:\n%s", content4)
	}

	customGlyphs := tui.BorderGlyphs{
		Top: '*', Bottom: '*', Left: '!', Right: '!',
		TopLeft: '1', TopRight: '2', BottomLeft: '3', BottomRight: '4',
	}
	pCustom := tui.Box(tui.Text("Hi")).BorderGlyphs(customGlyphs)
	rt5, err := tui.LoadView(pCustom)
	if err != nil {
		t.Fatal(err)
	}
	defer rt5.Close()
	rt5.Draw(screen, "")
	content5 := screenContent(screen)
	if !strings.Contains(content5, "1*") || !strings.Contains(content5, "3*") {
		t.Fatalf("expected custom glyphs '1*' and '3*', got:\n%s", content5)
	}
}

func TestBorderSidesSingle1x1IntersectionAndClipping(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(12, 6)

	view := tui.Column(
		tui.Box(tui.Text("L")).Border(tui.BorderLeft()).Size(4, 2).SetID("left_only"),
		tui.Box(tui.Text("R")).BorderSides(tui.BorderRight()).Size(4, 2).SetID("right_only"),
		tui.Box().BorderTop().BorderLeft().Size(3, 1).SetID("top_left_1h"),
		tui.Box().Border(tui.BorderAll()).Size(1, 1).SetID("one_by_one"),
	).SetID("root")

	rt, err := tui.LoadView(view)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	rt.Draw(screen, "")

	r0, _, _, _ := screen.GetContent(0, 0)
	r1, _, _, _ := screen.GetContent(1, 0)
	if r0 != '│' || r1 != 'L' {
		t.Fatalf("left-only border row0 = (%q, %q), want ('│', 'L')", r0, r1)
	}
	rr, _, _, _ := screen.GetContent(3, 2)
	rl, _, _, _ := screen.GetContent(0, 2)
	if rl != 'R' || rr != '│' {
		t.Fatalf("right-only border row2 = (%q, %q), want ('R', '│')", rl, rr)
	}
	tl0, _, _, _ := screen.GetContent(0, 4)
	tl1, _, _, _ := screen.GetContent(1, 4)
	if tl0 != '┌' || tl1 != '─' {
		t.Fatalf("top+left 3x1 intersection = (%q, %q), want ('┌', '─')", tl0, tl1)
	}
	ob0, _, _, _ := screen.GetContent(0, 5)
	if ob0 == ' ' || ob0 == 0 {
		t.Fatalf("expected 1x1 border cell to be drawn, got %q", ob0)
	}

	screen.SetSize(3, 2)
	clipped := tui.Box(tui.Text("clip")).Border(tui.BorderTop()).Size(8, 3).SetID("clipped")
	rt2, err := tui.LoadView(clipped)
	if err != nil {
		t.Fatal(err)
	}
	defer rt2.Close()
	rt2.Draw(screen, "")
	for x := 0; x < 3; x++ {
		ch, _, _, _ := screen.GetContent(x, 0)
		if ch != '─' {
			t.Fatalf("clipped top border at x=%d = %q, want '─'", x, ch)
		}
	}
}

type legacyPublicCanvas struct{}

func (legacyPublicCanvas) Width() int                                   { return 1 }
func (legacyPublicCanvas) Height() int                                  { return 1 }
func (legacyPublicCanvas) Bounds() tui.Rect                             { return tui.Rect{W: 1, H: 1} }
func (legacyPublicCanvas) SetCell(int, int, rune, ...tcell.Style)       {}
func (legacyPublicCanvas) Print(int, int, string, ...tcell.Style)       {}
func (legacyPublicCanvas) Printf(int, int, tcell.Style, string, ...any) {}
func (legacyPublicCanvas) Fill(tui.Rect, rune, ...tcell.Style)          {}
func (legacyPublicCanvas) LineH(int, int, int, rune, ...tcell.Style)    {}
func (legacyPublicCanvas) LineV(int, int, int, rune, ...tcell.Style)    {}
func (legacyPublicCanvas) IsFocused() bool                              { return false }

func TestPublicLegacyCanvasCompat(t *testing.T) {
	var c tui.Canvas = legacyPublicCanvas{}
	if _, ok := c.(tui.CursorCanvas); ok {
		t.Fatal("legacy canvas unexpectedly satisfies CursorCanvas")
	}
	if _, ok := c.(tui.ClusterCanvas); ok {
		t.Fatal("legacy canvas unexpectedly satisfies ClusterCanvas")
	}
	if _, ok := c.(tui.BlendCanvas); ok {
		t.Fatal("legacy canvas unexpectedly satisfies BlendCanvas")
	}
}

func TestCustomButtonStyles(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(30, 8)

	view := tui.Column(
		tui.Button("Save").Plain().SetID("b1"),
		tui.Button("Run").Chevrons().SetID("b2"),
		tui.Button("Cancel").Parens().SetID("b3"),
		tui.Button("Deploy").Prefix(">> ").Suffix(" <<").SetID("b4"),
	)

	rt, err := tui.LoadView(view)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	rt.Draw(screen, "")
	content := screenContent(screen)

	if !strings.Contains(content, "Save") || strings.Contains(content, "[ Save ]") {
		t.Fatalf("expected plain button without brackets, got:\n%s", content)
	}
	if !strings.Contains(content, "< Run >") {
		t.Fatalf("expected chevron button '< Run >', got:\n%s", content)
	}
	if !strings.Contains(content, "( Cancel )") {
		t.Fatalf("expected parens button '( Cancel )', got:\n%s", content)
	}
	if !strings.Contains(content, ">> Deploy <<") {
		t.Fatalf("expected custom prefix/suffix '>> Deploy <<', got:\n%s", content)
	}
}

func TestCustomCollectionCursorPrefix(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(30, 6)

	list := tui.List("Alpha", "Beta", "Gamma").
		SetID("list1").
		CursorPrefix("❯ ").
		SelectedFG("yellow").
		SelectedBG("blue").
		SelectedBold(true)

	rt, err := tui.LoadView(list)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	rt.Draw(screen, "")
	content := screenContent(screen)

	if !strings.Contains(content, "❯ Alpha") {
		t.Fatalf("expected cursor prefix '❯ Alpha', got:\n%s", content)
	}
}

func TestOnRawKeyInterception(t *testing.T) {
	rawHandled := false
	customWidget := tui.Custom(func(c tui.Canvas) {
		c.Print(0, 0, "Focusable custom widget")
	}).SetID("custom_editor").Focusable(true).OnRawKey(func(e *tcell.EventKey) bool {
		if e.Key() == tcell.KeyRune && e.Rune() == 'x' {
			rawHandled = true
			return true
		}
		return false
	})

	rt, err := tui.LoadView(customWidget)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	screen := tcell.NewSimulationScreen("UTF-8")
	_ = screen.Init()
	defer screen.Fini()
	screen.SetSize(40, 5)
	rt.Draw(screen, "")

	if rt.Focus() != "custom_editor" {
		t.Fatalf("expected focus on custom_editor, got %q", rt.Focus())
	}

	err = rt.Key(tcell.NewEventKey(tcell.KeyRune, 'x', 0))
	if err != nil {
		t.Fatal(err)
	}
	if !rawHandled {
		t.Fatalf("expected OnRawKey to intercept and handle rune 'x'")
	}
}

func TestOnPasteInterception(t *testing.T) {
	pastedCh := make(chan string, 1)
	customWidget := tui.Custom(func(c tui.Canvas) {
		c.Print(0, 0, "Paste target")
	}).SetID("custom_paste").OnPaste(func(text string) bool {
		pastedCh <- text
		return true
	})

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 5)

	ready := make(chan struct{})
	p := tui.NewProgram(
		tui.WithView(customWidget),
		tui.WithScreen(sim),
		tui.WithPaste(true),
		tui.WithOnReady(func(rt *tui.Runtime) {
			if rt.Focus() != "custom_paste" {
				t.Errorf("expected focus on custom_paste, got %q", rt.Focus())
			}
			close(ready)
		}),
	)

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()

	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for OnReady")
	}

	sim.PostEventWait(tcell.NewEventPaste(true))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyRune, 'h', 0))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyRune, 'i', 0))
	sim.PostEventWait(tcell.NewEventPaste(false))

	select {
	case got := <-pastedCh:
		if got != "hi" {
			t.Fatalf("expected OnPaste to receive %q, got %q", "hi", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for OnPaste")
	}

	p.Quit()
	if err := <-errCh; err != nil {
		t.Fatalf("Run() error: %v", err)
	}
}
