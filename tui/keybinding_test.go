package tui

import (
	"bytes"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestAppReservedKeysAndKeyBindingRegistry(t *testing.T) {
	var clipBuf bytes.Buffer
	clip := NewOSC52Clipboard(&clipBuf)

	bindings := []KeyBinding{
		NewKeyBinding([]string{"ctrl+p"}, "palette", "Open Palette").WithCategory("App"),
		NewKeyBinding([]string{"ctrl+x b"}, "switch_buf", "Switch Buffer").WithCategory("Nav"),
		NewKeyBinding([]string{"f9"}, "disabled_act", "Disabled").WithEnabled(false),
	}

	var paletteCalls, bufCalls, disabledCalls atomic.Int32
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(80, 12)

	ready := make(chan struct{})
	p := NewProgram(
		WithView(Column(
			Input("placeholder", "text").Text("hello").SetID("inp"),
			HelpFromBindings(bindings...).SetID("help"),
		).SetID("root")),
		WithScreen(sim),
		WithClipboard(clip),
		WithReservedKeys(AppReservedKeys()),
		WithKeyBindings(bindings...),
		WithAction("palette", func(_ *Runtime, _ any) error {
			paletteCalls.Add(1)
			return nil
		}),
		WithAction("switch_buf", func(_ *Runtime, _ any) error {
			bufCalls.Add(1)
			return nil
		}),
		WithAction("disabled_act", func(_ *Runtime, _ any) error {
			disabledCalls.Add(1)
			return nil
		}),
		WithOnReady(func(_ *Runtime) { close(ready) }),
	)

	errCh := make(chan error, 1)
	go func() { errCh <- p.Run() }()
	<-ready

	sim.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlP, 0, tcell.ModCtrl))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlX, 0, tcell.ModCtrl))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyRune, 'b', tcell.ModNone))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyF9, 0, tcell.ModNone))
	sim.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlQ, 0, tcell.ModCtrl))

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Program.Run failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		p.Quit()
		t.Fatal("timed out waiting for Program exit")
	}

	copied, err := clip.Read()
	if err != nil || copied != "hello" {
		t.Fatalf("AppReservedKeys should let Ctrl+C copy from focused input, got %q (%v)", copied, err)
	}
	if paletteCalls.Load() != 1 {
		t.Fatalf("expected paletteCalls=1, got %d", paletteCalls.Load())
	}
	if bufCalls.Load() != 1 {
		t.Fatalf("expected chord switch_buf calls=1, got %d", bufCalls.Load())
	}
	if disabledCalls.Load() != 0 {
		t.Fatalf("expected disabled_act calls=0, got %d", disabledCalls.Load())
	}
}
