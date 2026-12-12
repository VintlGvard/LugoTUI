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
	pumpStarted chan struct{}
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
	select {
	case s.pumpStarted <- struct{}{}:
	default:
	}
	defer func() {
		s.activePumps.Add(-1)
		s.record("pump_stop")
	}()
	s.SimulationScreen.ChannelEvents(ch, quit)
}

func (s *suspendSpyScreen) waitForPump(t *testing.T) {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case <-s.pumpStarted:
	case <-timer.C:
		t.Fatal("input pump did not start")
	}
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
	spy := &suspendSpyScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), pumpStarted: make(chan struct{}, 1)}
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
	spy.waitForPump(t)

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
	spy.waitForPump(t)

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

func TestExecSuspendGuardCoversInitialView(t *testing.T) {
	var p *Program
	var execErr, suspendErr error
	p = NewProgram(WithCheck(), WithViewFunc(func(*Runtime) *Node {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		execErr = p.ExecContext(ctx, nil, nil)
		suspendErr = p.SuspendContext(ctx, nil)
		return Text("ready")
	}))
	if err := p.Run(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(execErr, ErrCallFromOwner) || !errors.Is(suspendErr, ErrCallFromOwner) {
		t.Fatalf("initial view waited for its own queue: Exec=%v Suspend=%v", execErr, suspendErr)
	}
	if p.ownerGID.Load() != 0 || len(p.control) != 0 {
		t.Fatal("owner or control request leaked after Run")
	}
}

func TestExecSuspendFromOwnerCallbacksAndDeadlockGuard(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not available")
	}

	headless, err := LoadView(Column(Text("H").SetID("h")).SetID("root"))
	if err != nil {
		t.Fatal(err)
	}
	defer headless.Close()
	if err := headless.Exec(exec.Command(sh, "-c", "true"), nil); !errors.Is(err, ErrNoProgram) {
		t.Fatalf("expected ErrNoProgram on headless Exec, got %v", err)
	}
	if err := headless.Suspend(func() error { return nil }, nil); !errors.Is(err, ErrNoProgram) {
		t.Fatalf("expected ErrNoProgram on headless Suspend, got %v", err)
	}

	spy := &suspendSpyScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
	if err := spy.Init(); err != nil {
		t.Fatal(err)
	}
	defer spy.Fini()
	spy.SetSize(40, 8)

	before := runtime.NumGoroutine()
	drawnCh := make(chan struct{}, 32)
	var mu sync.Mutex
	var order []string
	var readyExecErr, readySuspErr error
	var actionExecErr, actionSuspErr error
	var sandboxExecErr error
	var out1, out2 bytes.Buffer

	var p *Program
	p = NewProgram(
		WithViewFunc(func(rt *Runtime) *Node {
			return Text(rt.String("status", "init")).SetID("lbl")
		}),
		WithScreen(spy),
		WithOnReady(func(rt *Runtime) {
			readyExecErr = p.Exec(exec.Command(sh, "-c", "true"), nil)
			readySuspErr = p.Suspend(func() error { return nil })
		}),
		WithAction("owner_flow", func(rt *Runtime, _ any) error {
			actionExecErr = p.Exec(exec.Command(sh, "-c", "true"), nil)
			actionSuspErr = p.Suspend(func() error { return nil })

			cmd1 := exec.Command(sh, "-c", "printf 'owner-exec'")
			cmd1.Stdout = &out1
			if err := rt.Exec(cmd1, func(cbErr error) {
				mu.Lock()
				order = append(order, "rt_exec_done")
				mu.Unlock()
				if cbErr == nil {
					_ = rt.Set("status", "after_rt_exec")
				}
			}); err != nil {
				return err
			}

			if err := rt.Suspend(func() error {
				mu.Lock()
				order = append(order, "rt_susp_work")
				mu.Unlock()
				return nil
			}, func(cbErr error) {
				mu.Lock()
				order = append(order, "rt_susp_done")
				mu.Unlock()
				if cbErr == nil {
					_ = rt.Set("status", "after_rt_susp")
				}
				cmd2 := exec.Command(sh, "-c", "printf 'post-exec'")
				cmd2.Stdout = &out2
				_ = p.PostExec(cmd2, func(execErr error) {
					mu.Lock()
					if execErr == nil {
						order = append(order, "post_exec_done")
					}
					mu.Unlock()
					if execErr == nil {
						_ = rt.Set("status", "after_post_exec")
					}
					_ = p.PostSuspend(func() error {
						mu.Lock()
						order = append(order, "post_susp_work")
						mu.Unlock()
						return nil
					}, func(suspErr error) {
						mu.Lock()
						if suspErr == nil {
							order = append(order, "post_susp_done")
						}
						mu.Unlock()
						if suspErr == nil {
							_ = rt.Set("status", "all_done")
						}
					})
				})
			}); err != nil {
				return err
			}
			return nil
		}),
		WithAction("owner_sandbox", func(rt *Runtime, _ any) error {
			sandboxExecErr = rt.Exec(exec.Command(sh, "-c", "true"), nil)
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
	go func() {
		errCh <- p.Run()
	}()

	select {
	case <-drawnCh:
	case e := <-errCh:
		t.Fatalf("Program.Run exited early: %v", e)
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for initial draw")
	}

	if err := p.Send("owner_flow", nil); err != nil {
		p.Quit()
		t.Fatalf("owner_flow failed: %v", err)
	}

	deadline := time.After(3 * time.Second)
	for {
		mu.Lock()
		n := len(order)
		mu.Unlock()
		if n >= 6 {
			break
		}
		select {
		case <-drawnCh:
		case <-deadline:
			mu.Lock()
			gotOrder := append([]string(nil), order...)
			mu.Unlock()
			p.Quit()
			t.Fatalf("timed out waiting for owner callbacks, got order=%v", gotOrder)
		}
	}

	t.Setenv("LUGOTUI_SANDBOXED", "1")
	if err := p.Send("owner_sandbox", nil); err != nil {
		p.Quit()
		t.Fatalf("owner_sandbox Send failed: %v", err)
	}
	t.Setenv("LUGOTUI_SANDBOXED", "")

	p.Quit()
	select {
	case e := <-errCh:
		if e != nil {
			t.Fatalf("Program.Run failed: %v", e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Program.Run did not exit cleanly")
	}

	if !errors.Is(readyExecErr, ErrCallFromOwner) || !errors.Is(readySuspErr, ErrCallFromOwner) {
		t.Fatalf("expected ErrCallFromOwner from OnReady, got exec=%v suspend=%v", readyExecErr, readySuspErr)
	}
	if !errors.Is(actionExecErr, ErrCallFromOwner) || !errors.Is(actionSuspErr, ErrCallFromOwner) {
		t.Fatalf("expected ErrCallFromOwner from WithAction, got exec=%v suspend=%v", actionExecErr, actionSuspErr)
	}
	if !errors.Is(sandboxExecErr, ErrExecSandbox) {
		t.Fatalf("expected ErrExecSandbox from Runtime.Exec in sandbox, got %v", sandboxExecErr)
	}
	if out1.String() != "owner-exec" || out2.String() != "post-exec" {
		t.Fatalf("unexpected child outputs: %q / %q", out1.String(), out2.String())
	}

	mu.Lock()
	gotOrder := append([]string(nil), order...)
	mu.Unlock()
	wantOrder := []string{
		"rt_exec_done",
		"rt_susp_work",
		"rt_susp_done",
		"post_exec_done",
		"post_susp_work",
		"post_susp_done",
	}
	if len(gotOrder) != len(wantOrder) {
		t.Fatalf("order=%v, want %v", gotOrder, wantOrder)
	}
	for i := range wantOrder {
		if gotOrder[i] != wantOrder[i] {
			t.Fatalf("order=%v, want %v", gotOrder, wantOrder)
		}
	}

	waitDeadline := time.Now().Add(500 * time.Millisecond)
	for runtime.NumGoroutine() > before && time.Now().Before(waitDeadline) {
		runtime.Gosched()
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Fatalf("goroutine leak after owner Exec/Suspend: before=%d after=%d", before, after)
	}
}
