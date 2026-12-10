package tui

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

type suspendSpyScreen struct {
	tcell.SimulationScreen
	mu          sync.Mutex
	events      []string
	activePumps atomic.Int32
}

func (s *suspendSpyScreen) record(ev string) {
	s.mu.Lock()
	s.events = append(s.events, ev)
	s.mu.Unlock()
}

func (s *suspendSpyScreen) snapshotEvents() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.events...)
}

func (s *suspendSpyScreen) ChannelEvents(ch chan<- tcell.Event, quit <-chan struct{}) {
	s.activePumps.Add(1)
	s.record("pump_start")
	defer func() {
		s.activePumps.Add(-1)
		s.record("pump_stop")
	}()
	s.SimulationScreen.ChannelEvents(ch, quit)
}

func (s *suspendSpyScreen) DisableMouse() {
	s.record("disable_mouse")
	s.SimulationScreen.DisableMouse()
}

func (s *suspendSpyScreen) EnableMouse(flags ...tcell.MouseFlags) {
	s.record("enable_mouse")
	s.SimulationScreen.EnableMouse(flags...)
}

func (s *suspendSpyScreen) DisablePaste() {
	s.record("disable_paste")
	s.SimulationScreen.DisablePaste()
}

func (s *suspendSpyScreen) EnablePaste() {
	s.record("enable_paste")
	s.SimulationScreen.EnablePaste()
}

func (s *suspendSpyScreen) Suspend() error {
	s.record("suspend")
	return s.SimulationScreen.Suspend()
}

func (s *suspendSpyScreen) Resume() error {
	s.record("resume")
	return s.SimulationScreen.Resume()
}

func (s *suspendSpyScreen) Sync() {
	s.record("sync")
	s.SimulationScreen.Sync()
}

func TestProgramSuspendOrderErrorsPanicCancelAndRepeated(t *testing.T) {
	spy := &suspendSpyScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
	if err := spy.Init(); err != nil {
		t.Fatal(err)
	}
	defer spy.Fini()
	spy.SetSize(40, 8)

	drawnCh := make(chan struct{}, 32)
	var clicks atomic.Int32
	p := NewProgram(
		WithViewFunc(func(rt *Runtime) *Node {
			return Column(
				Textf("Size:%dx%d", spyWidth(rt), rt.Int("count")).SetID("lbl"),
				Button("Click", "inc").SetID("btn"),
			).SetID("root")
		}),
		WithScreen(spy),
		WithAction("inc", func(_ *Runtime, _ any) error {
			clicks.Add(1)
			return nil
		}),
		WithRendererFunc(func(screen tcell.Screen, rt *Runtime, diagnostic string) {
			rt.Draw(screen, diagnostic)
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
	<-drawnCh

	var pumpsDuringFn int32
	if err := p.Suspend(func() error {
		pumpsDuringFn = spy.activePumps.Load()
		spy.record("child_work")
		spy.SetSize(72, 16)
		return nil
	}); err != nil {
		t.Fatalf("Suspend #1 failed: %v", err)
	}
	if pumpsDuringFn != 0 {
		t.Fatalf("expected ChannelEvents pump stopped during Suspend, active=%d", pumpsDuringFn)
	}
	<-drawnCh

	trace := strings.Join(spy.snapshotEvents(), ",")
	wantSeq := []string{"pump_stop", "disable_mouse", "disable_paste", "suspend", "child_work", "resume", "enable_mouse", "enable_paste", "sync", "pump_start"}
	lastIdx := -1
	for _, step := range wantSeq {
		idx := strings.Index(trace[lastIdx+1:], step)
		if idx < 0 {
			t.Fatalf("missing step %q after pos %d in trace: %s", step, lastIdx, trace)
		}
		lastIdx = lastIdx + 1 + idx
	}

	errBoom := errors.New("boom")
	if err := p.Suspend(func() error { return errBoom }); !errors.Is(err, errBoom) {
		t.Fatalf("expected Suspend error propagation, got %v", err)
	}

	if err := p.Suspend(func() error { panic("explode") }); !errors.Is(err, ErrPanicRecovered) {
		t.Fatalf("expected ErrPanicRecovered on child panic, got %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	cancelDone := make(chan error, 1)
	go func() {
		cancelDone <- p.SuspendContext(ctx, func() error {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		})
	}()
	<-started
	cancel()
	if err := <-cancelDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from SuspendContext, got %v", err)
	}

	spy.PostEventWait(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()
	for clicks.Load() < 1 {
		select {
		case <-drawnCh:
		case <-timeout.C:
			t.Fatal("input pump did not resume after Suspend sequences")
		}
	}
}

func spyWidth(rt *Runtime) int {
	if n := rt.Node("root"); n != nil {
		return n.Rect.W
	}
	return 0
}

func TestProgramExecSandboxQuitAndNoGoroutineLeak(t *testing.T) {
	before := runtime.NumGoroutine()

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(40, 8)

	ready := make(chan struct{})
	p := NewProgram(
		WithView(Text("exec-test").SetID("lbl")),
		WithScreen(sim),
		WithOnReady(func(_ *Runtime) { close(ready) }),
	)
	errCh := make(chan error, 1)
	go func() { errCh <- p.Run() }()
	<-ready

	if sh, err := exec.LookPath("sh"); err == nil {
		var out1, out2 bytes.Buffer
		doneCh := make(chan error, 1)
		cmd1 := exec.Command(sh, "-c", "printf 'one'")
		cmd1.Stdout = &out1
		cmd1.Stderr = &out1
		if err := p.Exec(cmd1, func(e error) { doneCh <- e }); err != nil {
			p.Quit()
			t.Fatalf("Exec #1 failed: %v", err)
		}
		if e := <-doneCh; e != nil || out1.String() != "one" {
			p.Quit()
			t.Fatalf("Exec #1 callback=(%v, %q)", e, out1.String())
		}

		cmd2 := exec.Command(sh, "-c", "printf 'two'")
		cmd2.Stdout = &out2
		cmd2.Stderr = &out2
		if err := p.Exec(cmd2, func(e error) { doneCh <- e }); err != nil {
			p.Quit()
			t.Fatalf("Exec #2 failed: %v", err)
		}
		if e := <-doneCh; e != nil || out2.String() != "two" {
			p.Quit()
			t.Fatalf("Exec #2 callback=(%v, %q)", e, out2.String())
		}

		t.Setenv("LUGOTUI_SANDBOXED", "1")
		cmdSB := exec.Command(sh, "-c", "printf 'bad'")
		if err := p.Exec(cmdSB, nil); !errors.Is(err, ErrExecSandbox) {
			p.Quit()
			t.Fatalf("expected ErrExecSandbox under LUGOTUI_SANDBOXED=1, got %v", err)
		}
		t.Setenv("LUGOTUI_SANDBOXED", "")

		pr, pw := io.Pipe()
		cmdLong := exec.Command(sh, "-c", "printf 'READY\n'; exec sleep 30")
		cmdLong.Stdin = bytes.NewBuffer(nil)
		cmdLong.Stdout = pw
		cmdLong.Stderr = io.Discard
		execErrCh := make(chan error, 1)
		go func() {
			execErrCh <- p.Exec(cmdLong, nil)
		}()
		buf := make([]byte, 16)
		if _, err := pr.Read(buf); err != nil {
			_ = pr.Close()
			_ = pw.Close()
			p.Quit()
			t.Fatalf("failed waiting for child ready: %v", err)
		}
		_ = pr.Close()
		_ = pw.Close()
		p.Quit()
		<-execErrCh
	} else {
		p.Quit()
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Program.Run failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Program.Run did not exit cleanly after Quit during Exec")
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Fatalf("goroutine leak after Program.Exec + Quit: before=%d after=%d", before, after)
	}
}
