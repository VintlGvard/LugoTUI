package tui

import (
	"bytes"
	"context"
	"os/exec"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

type gateSpyClipboard struct {
	mu     sync.Mutex
	text   string
	writes []string
}

func (c *gateSpyClipboard) Read() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.text, nil
}

func (c *gateSpyClipboard) Write(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.writes = append(c.writes, text)
	c.text = text
	return nil
}

func (c *gateSpyClipboard) setRead(text string) {
	c.mu.Lock()
	c.text = text
	c.mu.Unlock()
}

func (c *gateSpyClipboard) snapshotWrites() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.writes...)
}

func TestW2CompatibilityConcurrencyAndLeakGate(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(60, 14)

	primary := &gateSpyClipboard{}
	var osc bytes.Buffer
	comp := NewCompositeClipboard(CompositeClipboardOptions{
		Primary:          primary,
		Fallback:         NewOSC52Clipboard(&osc),
		WritePolicy:      WriteBoth,
		AllowScreenOSC52: true,
	})

	baseGoroutines := runtime.NumGoroutine()
	readyCh := make(chan struct{})
	drawnCh := make(chan struct{}, 128)
	var mu sync.Mutex
	var chordCount, wakeCount, ctrlCCount atomic.Int32
	var needsMotion bool
	var focusedState bool
	var needsTick bool
	var selText string
	var inpVal string

	bindings := []KeyBinding{
		NewKeyBinding([]string{"leader h"}, "open_help", "Open help").WithCategory("General"),
	}

	p := NewProgram(
		WithTitle("W2\x1b]0;hack\x07Gate"),
		WithReservedKeys(AppReservedKeys()),
		WithLeader("Ctrl-X", 500*time.Millisecond),
		WithKeyBindings(bindings...),
		WithClipboard(comp),
		WithCopyOnSelect(true),
		WithScreen(sim),
		WithViewFunc(func(rt *Runtime) *Node {
			return Column(
				Text("Copy Привет 🌍").SetID("sel").Selectable(true).CopyOnSelect(true),
				Input("").SetID("inp").Prop("cursor_style", CursorBar).Prop("cursor_mode", "blink"),
				Input("secret").SetID("pw").Echo("password"),
				Button("OK", "ok").SetID("btn"),
			).SetID("root").Key("Ctrl-C", "app_ctrl_c")
		}),
		WithAction("open_help", func(rt *Runtime, _ any) error {
			chordCount.Add(1)
			return nil
		}),
		WithAction("app_ctrl_c", func(rt *Runtime, _ any) error {
			ctrlCCount.Add(1)
			return nil
		}),
		WithOnReady(func(rt *Runtime) {
			_ = rt.SetFocus("btn")
			close(readyCh)
		}),
		WithRendererFunc(func(screen tcell.Screen, rt *Runtime, diagnostic string) {
			rt.Draw(screen, diagnostic)
			wakeCount.Add(1)
			mu.Lock()
			needsMotion = rt.runtime.NeedsMouseMotion()
			focusedState = rt.WindowFocused()
			needsTick = rt.NeedsTick()
			selText = rt.Selection().NodeID
			inpVal = rt.State("inp").Value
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

	waitSig := func(ch <-chan struct{}, label string) {
		t.Helper()
		select {
		case <-ch:
		case err := <-errCh:
			t.Fatalf("%s: unexpected Run exit: %v", label, err)
		case <-time.After(3 * time.Second):
			t.Fatalf("timed out waiting for %s", label)
		}
	}

	waitSig(readyCh, "readyCh")
	waitSig(drawnCh, "initial draw")

	mu.Lock()
	if needsMotion || !focusedState || needsTick {
		mu.Unlock()
		t.Fatalf("unexpected initial gate state: motion=%v focused=%v tick=%v", needsMotion, focusedState, needsTick)
	}
	mu.Unlock()

	sim.InjectKey(tcell.KeyCtrlX, 0, tcell.ModCtrl)
	waitSig(drawnCh, "chord prefix")
	sim.InjectKey(tcell.KeyRune, 'h', 0)
	deadline := time.After(2 * time.Second)
	for chordCount.Load() == 0 {
		select {
		case <-drawnCh:
		case <-deadline:
			t.Fatal("chord action did not fire")
		}
	}

	sim.InjectKey(tcell.KeyCtrlC, 0, tcell.ModCtrl)
	deadline = time.After(2 * time.Second)
	for ctrlCCount.Load() == 0 {
		select {
		case <-drawnCh:
		case <-deadline:
			t.Fatal("AppReservedKeys Ctrl+C was not dispatched to app")
		}
	}

	sim.InjectKey(tcell.KeyTab, 0, 0)
	deadline = time.After(2 * time.Second)
	for {
		mu.Lock()
		nt := needsTick
		mu.Unlock()
		if nt {
			break
		}
		select {
		case <-drawnCh:
		case <-deadline:
			t.Fatal("expected blinking cursor tick after focusing inp")
		}
	}

	primary.setRead("pasted-w2")
	sim.InjectKey(tcell.KeyCtrlV, 0, tcell.ModCtrl)
	deadline = time.After(2 * time.Second)
	for {
		mu.Lock()
		got := inpVal
		mu.Unlock()
		if got == "pasted-w2" {
			break
		}
		select {
		case <-drawnCh:
		case <-deadline:
			t.Fatalf("async paste did not complete, inp=%q", got)
		}
	}

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				_ = p.RequestRender()
			}
		}()
	}
	wg.Wait()
	if wakeCount.Load() == 0 {
		t.Fatal("expected renders after RequestRender flood")
	}

	if err := sim.PostEvent(tcell.NewEventFocus(false)); err != nil {
		t.Fatal(err)
	}
	deadline = time.After(2 * time.Second)
	for {
		mu.Lock()
		f, nt := focusedState, needsTick
		mu.Unlock()
		if !f && !nt {
			break
		}
		select {
		case <-drawnCh:
		case <-deadline:
			t.Fatalf("expected unfocused blink pause, focused=%v needsTick=%v", f, nt)
		}
	}
	if err := sim.PostEvent(tcell.NewEventFocus(true)); err != nil {
		t.Fatal(err)
	}

	if err := p.Suspend(func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	doneExec := make(chan error, 1)
	if err := p.ExecContext(context.Background(), exec.Command("true"), func(err error) {
		doneExec <- err
	}); err != nil {
		t.Fatal(err)
	}
	if err := <-doneExec; err != nil {
		t.Fatal(err)
	}

	sim.InjectMouse(0, 0, tcell.ButtonPrimary, 0)
	sim.InjectMouse(12, 0, tcell.ButtonPrimary, 0)
	sim.InjectMouse(12, 0, tcell.ButtonNone, 0)
	deadline = time.After(2 * time.Second)
	for {
		writes := primary.snapshotWrites()
		if len(writes) > 0 && writes[len(writes)-1] == "Copy Привет " {
			break
		}
		select {
		case <-drawnCh:
		case <-deadline:
			t.Fatalf("expected selectable text copy_on_select, writes=%v selNode=%q", writes, selText)
		}
	}

	sim.InjectKey(tcell.KeyEscape, 0, 0)
	waitSig(drawnCh, "esc clear selection")

	writesBeforePW := len(primary.snapshotWrites())
	sim.InjectKey(tcell.KeyTab, 0, 0)
	waitSig(drawnCh, "tab to pw")
	sim.InjectKey(tcell.KeyCtrlC, 0, tcell.ModCtrl)
	waitSig(drawnCh, "ctrl+c on pw")
	if len(primary.snapshotWrites()) != writesBeforePW {
		t.Fatalf("password field leaked to clipboard: %v", primary.snapshotWrites())
	}

	p.Quit()
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(osc.Bytes(), []byte("\x1b]52;c;")) {
		t.Fatalf("expected explicit OSC52 copy sequence")
	}

	runtime.Gosched()
	if got := runtime.NumGoroutine(); got > baseGoroutines+2 {
		t.Fatalf("goroutine leak detected: base=%d after=%d", baseGoroutines, got)
	}
}
