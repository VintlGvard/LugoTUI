package tui

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

type terminalControlsSpyScreen struct {
	tcell.SimulationScreen
	mu           sync.Mutex
	titles       []string
	mouseCalls   []bool
	focusCalls   []bool
	pasteCalls   []bool
	cursorStyles []tcell.CursorStyle
	hideCursors  int
	finiCalls    int
}

func (s *terminalControlsSpyScreen) SetTitle(title string) {
	s.mu.Lock()
	s.titles = append(s.titles, title)
	s.mu.Unlock()
	s.SimulationScreen.SetTitle(title)
}

func (s *terminalControlsSpyScreen) EnableMouse(flags ...tcell.MouseFlags) {
	s.mu.Lock()
	s.mouseCalls = append(s.mouseCalls, true)
	s.mu.Unlock()
	s.SimulationScreen.EnableMouse(flags...)
}

func (s *terminalControlsSpyScreen) DisableMouse() {
	s.mu.Lock()
	s.mouseCalls = append(s.mouseCalls, false)
	s.mu.Unlock()
	s.SimulationScreen.DisableMouse()
}

func (s *terminalControlsSpyScreen) EnableFocus() {
	s.mu.Lock()
	s.focusCalls = append(s.focusCalls, true)
	s.mu.Unlock()
	s.SimulationScreen.EnableFocus()
}

func (s *terminalControlsSpyScreen) DisableFocus() {
	s.mu.Lock()
	s.focusCalls = append(s.focusCalls, false)
	s.mu.Unlock()
	s.SimulationScreen.DisableFocus()
}

func (s *terminalControlsSpyScreen) EnablePaste() {
	s.mu.Lock()
	s.pasteCalls = append(s.pasteCalls, true)
	s.mu.Unlock()
	s.SimulationScreen.EnablePaste()
}

func (s *terminalControlsSpyScreen) DisablePaste() {
	s.mu.Lock()
	s.pasteCalls = append(s.pasteCalls, false)
	s.mu.Unlock()
	s.SimulationScreen.DisablePaste()
}

func (s *terminalControlsSpyScreen) SetCursorStyle(style tcell.CursorStyle, colors ...tcell.Color) {
	s.mu.Lock()
	s.cursorStyles = append(s.cursorStyles, style)
	s.mu.Unlock()
	s.SimulationScreen.SetCursorStyle(style, colors...)
}

func (s *terminalControlsSpyScreen) HideCursor() {
	s.mu.Lock()
	s.hideCursors++
	s.mu.Unlock()
	s.SimulationScreen.HideCursor()
}

func (s *terminalControlsSpyScreen) Fini() {
	s.mu.Lock()
	s.finiCalls++
	s.mu.Unlock()
	s.SimulationScreen.Fini()
}

func (s *terminalControlsSpyScreen) snapshot() (titles []string, mouse, focus, paste []bool, styles []tcell.CursorStyle, hides, finis int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.titles...),
		append([]bool(nil), s.mouseCalls...),
		append([]bool(nil), s.focusCalls...),
		append([]bool(nil), s.pasteCalls...),
		append([]tcell.CursorStyle(nil), s.cursorStyles...),
		s.hideCursors,
		s.finiCalls
}

func TestTerminalControlsTitleMouseAndFocusBlinkPause(t *testing.T) {
	spy := &terminalControlsSpyScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
	if err := spy.Init(); err != nil {
		t.Fatal(err)
	}
	spy.SetSize(40, 10)

	drawnCh := make(chan struct{}, 64)
	readyCh := make(chan struct{})
	var mu sync.Mutex
	var events []string
	var focusedSnap bool
	var needsTickSnap bool
	var titleSnap string

	p := NewProgram(
		WithTitle("Init\x1b]0;evil\x07Title"),
		WithFocusEvents(true),
		WithLeader("Ctrl-X", time.Second),
		WithScreen(spy),
		WithView(Column(
			Input("edit").SetID("inp").Prop("cursor_style", CursorBlinkingBar).Prop("cursor_mode", "blink"),
			Button("Go", "go").SetID("btn").HoverBG("#123456"),
		).SetID("root").Key("leader f", "chorded")),
		WithOnReady(func(rt *Runtime) {
			_ = rt.SetFocus("inp")
			close(readyCh)
		}),
		WithOnFocus(func(rt *Runtime, focused bool) error {
			mu.Lock()
			if focused {
				events = append(events, "on_focus")
			} else {
				events = append(events, "on_blur")
			}
			mu.Unlock()
			return nil
		}),
		WithAction("window_focus", func(rt *Runtime, _ any) error {
			mu.Lock()
			events = append(events, "action_focus")
			mu.Unlock()
			return nil
		}),
		WithAction("window_blur", func(rt *Runtime, _ any) error {
			mu.Lock()
			events = append(events, "action_blur")
			mu.Unlock()
			return nil
		}),
		WithRendererFunc(func(screen tcell.Screen, rt *Runtime, diagnostic string) {
			rt.Draw(screen, diagnostic)
			mu.Lock()
			focusedSnap = rt.WindowFocused()
			needsTickSnap = rt.NeedsTick()
			titleSnap = rt.Title()
			mu.Unlock()
			select {
			case drawnCh <- struct{}{}:
			default:
			}
		}),
	)

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()

	waitReadyOrDraw := func(ch <-chan struct{}, label string) {
		t.Helper()
		select {
		case <-ch:
		case err := <-errCh:
			t.Fatalf("%s: Run returned early: %v", label, err)
		case <-time.After(3 * time.Second):
			t.Fatalf("timed out waiting for %s", label)
		}
	}

	waitReadyOrDraw(readyCh, "readyCh")
	waitReadyOrDraw(drawnCh, "initial drawnCh")

	mu.Lock()
	if !focusedSnap || !needsTickSnap || titleSnap != "InitTitle" {
		mu.Unlock()
		t.Fatalf("unexpected initial state: focused=%v needsTick=%v title=%q", focusedSnap, needsTickSnap, titleSnap)
	}
	mu.Unlock()

	if err := p.SetTitle("Next\x1b[31mTitle\n"); err != nil {
		t.Fatal(err)
	}
	<-drawnCh
	mu.Lock()
	if titleSnap != "NextTitle" {
		mu.Unlock()
		t.Fatalf("expected sanitized Program title NextTitle, got %q", titleSnap)
	}
	mu.Unlock()

	if err := p.SetMouse(false); err != nil {
		t.Fatal(err)
	}
	<-drawnCh
	if err := p.SetMouse(true); err != nil {
		t.Fatal(err)
	}
	<-drawnCh

	spy.InjectKey(tcell.KeyCtrlX, 0, tcell.ModCtrl)
	<-drawnCh

	if err := spy.PostEvent(tcell.NewEventFocus(false)); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(2 * time.Second)
	for {
		mu.Lock()
		doneBlur := !focusedSnap && !needsTickSnap && len(events) >= 2
		mu.Unlock()
		if doneBlur {
			break
		}
		select {
		case <-drawnCh:
		case <-deadline:
			t.Fatal("timed out waiting for blur draw")
		}
	}

	if err := spy.PostEvent(tcell.NewEventFocus(true)); err != nil {
		t.Fatal(err)
	}
	deadline = time.After(2 * time.Second)
	for {
		mu.Lock()
		doneFocus := focusedSnap && needsTickSnap && len(events) >= 4
		mu.Unlock()
		if doneFocus {
			break
		}
		select {
		case <-drawnCh:
		case <-deadline:
			t.Fatal("timed out waiting for focus draw")
		}
	}

	if err := p.Suspend(func() error {
		spy.SetSize(64, 16)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	<-drawnCh

	p.Quit()
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	gotEvents := append([]string(nil), events...)
	mu.Unlock()
	if len(gotEvents) != 4 || gotEvents[0] != "on_blur" || gotEvents[1] != "action_blur" || gotEvents[2] != "on_focus" || gotEvents[3] != "action_focus" {
		t.Fatalf("unexpected focus event sequence: %v", gotEvents)
	}

	titles, mouse, focus, paste, styles, hides, finis := spy.snapshot()
	if len(titles) < 3 || titles[0] != "InitTitle" || titles[1] != "NextTitle" || titles[len(titles)-1] != "NextTitle" {
		t.Fatalf("unexpected title history: %v", titles)
	}
	if len(mouse) == 0 || mouse[len(mouse)-1] {
		t.Fatalf("expected mouse disabled on exit, got %v", mouse)
	}
	if len(focus) == 0 || focus[len(focus)-1] {
		t.Fatalf("expected focus disabled on exit, got %v", focus)
	}
	if len(paste) == 0 || paste[len(paste)-1] {
		t.Fatalf("expected paste disabled on exit, got %v", paste)
	}
	if hides == 0 || finis != 1 {
		t.Fatalf("expected cursor hide and Fini on exit, hides=%d finis=%d", hides, finis)
	}
	hasSteadyBar := false
	for _, st := range styles {
		if st == tcell.CursorStyleSteadyBar {
			hasSteadyBar = true
			break
		}
	}
	if !hasSteadyBar {
		t.Fatalf("expected CursorStyleSteadyBar while window blurred, got %v", styles)
	}
}

func TestRuntimeSetTitleAndSetMouseInAction(t *testing.T) {
	spy := &terminalControlsSpyScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
	if err := spy.Init(); err != nil {
		t.Fatal(err)
	}
	spy.SetSize(30, 6)

	var ready atomic.Bool
	drawnCh := make(chan struct{}, 16)
	p := NewProgram(
		WithScreen(spy),
		WithView(Column(Button("Apply", "apply").SetID("b")).SetID("root")),
		WithAction("apply", func(rt *Runtime, _ any) error {
			rt.SetTitle("Action\x1b]2;x\x07Title")
			rt.SetMouse(false)
			return nil
		}),
		WithRendererFunc(func(screen tcell.Screen, rt *Runtime, diagnostic string) {
			rt.Draw(screen, diagnostic)
			ready.Store(true)
			select {
			case drawnCh <- struct{}{}:
			default:
			}
		}),
	)

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()

	<-drawnCh
	if err := p.Send("apply", nil); err != nil {
		t.Fatal(err)
	}
	<-drawnCh
	p.Quit()
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}

	titles, mouse, _, _, _, _, _ := spy.snapshot()
	foundTitle := false
	for _, tl := range titles {
		if tl == "ActionTitle" {
			foundTitle = true
			break
		}
	}
	if !foundTitle {
		t.Fatalf("expected sanitized ActionTitle from Runtime.SetTitle, got %v", titles)
	}
	if len(mouse) < 2 || mouse[len(mouse)-1] {
		t.Fatalf("expected mouse disabled by action and on exit, got %v", mouse)
	}
}
