package tui

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

type gatedClipboard struct {
	mu      sync.Mutex
	text    string
	started chan struct{}
	release chan struct{}
	cancels atomic.Int32
}

func (c *gatedClipboard) Read() (string, error) {
	return c.ReadContext(context.Background())
}

func (c *gatedClipboard) ReadContext(ctx context.Context) (string, error) {
	select {
	case c.started <- struct{}{}:
	default:
	}
	select {
	case <-ctx.Done():
		c.cancels.Add(1)
		return "", ctx.Err()
	case <-c.release:
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.text, nil
	}
}

func (c *gatedClipboard) Write(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.text = text
	return nil
}

func (c *gatedClipboard) WriteContext(ctx context.Context, text string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.Write(text)
}

type pasteTestSnapshot struct {
	v1    string
	v2    string
	vm    string
	focus string
}

func TestAsyncPasteNonBlockingAndStaleTargetGuards(t *testing.T) {
	clip := &gatedClipboard{
		text:    "ASYNC_SECRET_PASTE",
		started: make(chan struct{}, 4),
		release: make(chan struct{}, 4),
	}

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(60, 10)

	showModal := false
	drawnCh := make(chan struct{}, 64)
	var snapMu sync.Mutex
	var snap pasteTestSnapshot
	getSnap := func() pasteTestSnapshot {
		snapMu.Lock()
		defer snapMu.Unlock()
		return snap
	}

	p := NewProgram(
		WithViewFunc(func(_ *Runtime) *Node {
			return Box(
				Column(
					Input("first", "v1").SetID("inp1"),
					Input("second", "v2").SetID("inp2"),
				),
				If(showModal, Modal("dlg", "Modal", Input("modal", "vm").SetID("inp_modal"))),
			).SetID("root")
		}),
		WithScreen(sim),
		WithClipboard(clip),
		WithAction("open_modal", func(rt *Runtime, _ any) error {
			showModal = true
			return rt.Set("modal_flag", true)
		}),
		WithRendererFunc(func(screen tcell.Screen, rt *Runtime, diagnostic string) {
			rt.Draw(screen, diagnostic)
			snapMu.Lock()
			snap = pasteTestSnapshot{
				v1:    rt.State("inp1").Value,
				v2:    rt.State("inp2").Value,
				vm:    rt.State("inp_modal").Value,
				focus: rt.Focus(),
			}
			snapMu.Unlock()
			select {
			case drawnCh <- struct{}{}:
			default:
			}
		}),
	)

	errCh := make(chan error, 1)
	go func() { errCh <- p.Run() }()
	defer func() {
		p.Quit()
		<-errCh
	}()

	waitFor := func(cond func(pasteTestSnapshot) bool, desc string) {
		t.Helper()
		timeout := time.NewTimer(2 * time.Second)
		defer timeout.Stop()
		for {
			s := getSnap()
			if cond(s) {
				return
			}
			select {
			case <-drawnCh:
			case <-timeout.C:
				t.Fatalf("timed out waiting for %s; snapshot=%+v", desc, getSnap())
			}
		}
	}

	<-drawnCh

	sim.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlV, 0, tcell.ModCtrl))
	select {
	case <-clip.started:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for async paste read to start")
	}

	sim.PostEventWait(tcell.NewEventKey(tcell.KeyRune, 'A', tcell.ModNone))
	waitFor(func(s pasteTestSnapshot) bool { return s.v1 == "A" }, "non-blocking rune A while clipboard busy")

	clip.release <- struct{}{}
	waitFor(func(s pasteTestSnapshot) bool { return s.v1 == "AASYNC_SECRET_PASTE" }, "async paste into inp1")

	clip.mu.Lock()
	clip.text = "STALE_FOCUS"
	clip.mu.Unlock()
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlV, 0, tcell.ModCtrl))
	<-clip.started
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	waitFor(func(s pasteTestSnapshot) bool { return s.focus == "inp2" }, "focus move to inp2")
	clip.release <- struct{}{}
	_ = p.RequestRender()
	<-drawnCh
	if s := getSnap(); s.v1 != "AASYNC_SECRET_PASTE" || s.v2 != "" {
		t.Fatalf("stale focus paste corrupted inputs: %+v", s)
	}

	clip.mu.Lock()
	clip.text = "STALE_MODAL"
	clip.mu.Unlock()
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlV, 0, tcell.ModCtrl))
	<-clip.started
	if err := p.Send("open_modal", nil); err != nil {
		t.Fatal(err)
	}
	clip.release <- struct{}{}
	waitFor(func(s pasteTestSnapshot) bool { return s.focus == "inp_modal" }, "modal focus")
	_ = p.RequestRender()
	<-drawnCh
	if s := getSnap(); s.v2 != "" || s.vm != "" {
		t.Fatalf("stale modal paste leaked: %+v", s)
	}

	sim.PostEventWait(tcell.NewEventPaste(true))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyRune, 'B', tcell.ModNone))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyRune, 'P', tcell.ModNone))
	sim.PostEventWait(tcell.NewEventPaste(false))
	waitFor(func(s pasteTestSnapshot) bool { return s.vm == "BP" }, "bracketed paste 'BP' into modal input")
}

func TestAsyncPasteCancelsOnQuitWithoutGoroutineLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	clip := &gatedClipboard{
		text:    "NEVER",
		started: make(chan struct{}, 2),
		release: make(chan struct{}),
	}

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(40, 6)

	ready := make(chan struct{})
	p := NewProgram(
		WithView(Input("p", "v").SetID("inp")),
		WithScreen(sim),
		WithClipboard(clip),
		WithOnReady(func(_ *Runtime) { close(ready) }),
	)
	errCh := make(chan error, 1)
	go func() { errCh <- p.Run() }()
	<-ready

	sim.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlV, 0, tcell.ModCtrl))
	<-clip.started
	p.Quit()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Program.Run failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Program did not exit promptly when async paste was in flight")
	}

	if clip.cancels.Load() < 1 {
		t.Fatalf("expected async clipboard ReadContext cancellation on Quit, cancels=%d", clip.cancels.Load())
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Fatalf("goroutine leak after Quit with pending async paste: before=%d after=%d", before, after)
	}
}
