package tui

import (
	"sync"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

type mouseModeSpyScreen struct {
	tcell.SimulationScreen
	mu    sync.Mutex
	modes []tcell.MouseFlags
}

func (s *mouseModeSpyScreen) EnableMouse(flags ...tcell.MouseFlags) {
	s.mu.Lock()
	var flag tcell.MouseFlags
	if len(flags) == 0 {
		flag = tcell.MouseMotionEvents
	} else {
		for _, f := range flags {
			flag |= f
		}
	}
	s.modes = append(s.modes, flag)
	s.mu.Unlock()
	s.SimulationScreen.EnableMouse(flags...)
}

func (s *mouseModeSpyScreen) lastMode() tcell.MouseFlags {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.modes) == 0 {
		return 0
	}
	return s.modes[len(s.modes)-1]
}

func (s *mouseModeSpyScreen) modesSnapshot() []tcell.MouseFlags {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]tcell.MouseFlags(nil), s.modes...)
}

func (s *mouseModeSpyScreen) hadMotion() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.modes {
		if m&tcell.MouseMotionEvents != 0 {
			return true
		}
	}
	return false
}

func TestHoverStyleAndDynamicMotionGating(t *testing.T) {
	staticSpy := &mouseModeSpyScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
	if err := staticSpy.Init(); err != nil {
		t.Fatal(err)
	}
	defer staticSpy.Fini()
	staticSpy.SetSize(40, 8)

	readyStatic := make(chan struct{})
	pStatic := NewProgram(
		WithView(Text("Plain static UI").SetID("plain")),
		WithScreen(staticSpy),
		WithOnReady(func(_ *Runtime) { close(readyStatic) }),
	)
	errCh := make(chan error, 1)
	go func() { errCh <- pStatic.Run() }()
	<-readyStatic
	staticSpy.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlQ, 0, tcell.ModCtrl))
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	if staticSpy.hadMotion() {
		t.Fatalf("idle static UI without hover/mouse listeners must NOT enable MouseMotionEvents: modes=%v", staticSpy.modesSnapshot())
	}

	dynSpy := &mouseModeSpyScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
	if err := dynSpy.Init(); err != nil {
		t.Fatal(err)
	}
	defer dynSpy.Fini()
	dynSpy.SetSize(40, 8)

	showHover := false
	drawnCh := make(chan struct{}, 16)
	pDyn := NewProgram(
		WithViewFunc(func(_ *Runtime) *Node {
			return Column(
				Text("Base").SetID("base"),
				If(showHover, Text("Hoverable").SetID("hov").FG("#ffffff").BG("#000000").HoverFG("#00ff00").HoverBG("#112233")),
			).SetID("root")
		}),
		WithScreen(dynSpy),
		WithAction("toggle", func(r *Runtime, _ any) error {
			showHover = !showHover
			return r.Set("flip", showHover)
		}),
		WithRendererFunc(func(screen tcell.Screen, rt *Runtime, diagnostic string) {
			rt.Draw(screen, diagnostic)
			select {
			case drawnCh <- struct{}{}:
			default:
			}
		}),
	)
	go func() { errCh <- pDyn.Run() }()
	defer func() {
		pDyn.Quit()
		if err := <-errCh; err != nil {
			t.Error(err)
		}
	}()
	<-drawnCh
	if dynSpy.lastMode()&tcell.MouseMotionEvents != 0 {
		t.Fatalf("expected MouseDragEvents before hoverable node mounts, got %v", dynSpy.lastMode())
	}

	if err := pDyn.Send("toggle", nil); err != nil {
		t.Fatal(err)
	}
	if err := pDyn.Sync(); err != nil {
		t.Fatal(err)
	}
	if dynSpy.lastMode()&tcell.MouseMotionEvents == 0 {
		t.Fatalf("expected MouseMotionEvents enabled once hoverable node mounted, modes=%v", dynSpy.modesSnapshot())
	}

	dynSpy.PostEventWait(tcell.NewEventMouse(1, 1, tcell.ButtonNone, tcell.ModNone))
	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()
	for {
		_, _, st, _ := dynSpy.GetContent(0, 1)
		fg, bg, _ := st.Decompose()
		if fg == tcell.NewRGBColor(0x00, 0xff, 0x00) && bg == tcell.NewRGBColor(0x11, 0x22, 0x33) {
			break
		}
		select {
		case <-drawnCh:
		case <-timeout.C:
			t.Fatalf("timed out waiting for hover redraw: last fg=%v bg=%v", fg, bg)
		}
	}

	if err := pDyn.Send("toggle", nil); err != nil {
		t.Fatal(err)
	}
	if err := pDyn.Sync(); err != nil {
		t.Fatal(err)
	}
	if dynSpy.lastMode()&tcell.MouseMotionEvents != 0 {
		t.Fatalf("expected MouseMotionEvents disabled after hoverable node unmounted, modes=%v", dynSpy.modesSnapshot())
	}
}
