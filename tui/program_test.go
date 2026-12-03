package tui_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func TestProgramLifecycleAndControl(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(60, 10)

	const src = `
local ui = require("ui")
ui.set("msg", "initial")
return {
	view = ui.column{
		id = "root",
		ui.text{ id = "lbl", bind = "msg" },
		ui.button{ id = "btn", text = "Fire", on_click = "fire" },
	},
	actions = {
		fire = function(payload)
			local suffix = payload and payload.suffix or "!"
			ui.set("msg", ui.get("msg") .. suffix)
			host.dispatch("fired", { msg = ui.get("msg") })
		end,
	},
}
`
	var (
		mwOrder      []string
		observedKeys []string
		renderCalls  atomic.Int32
		handledMsg   atomic.Value
	)
	ready := make(chan struct{})

	mw1 := func(next tui.EventHandler) tui.EventHandler {
		return func(r *tui.Runtime, ev tui.HostEvent) error {
			mwOrder = append(mwOrder, "mw1:"+ev.Action)
			return next(r, ev)
		}
	}
	mw2 := func(next tui.EventHandler) tui.EventHandler {
		return func(r *tui.Runtime, ev tui.HostEvent) error {
			mwOrder = append(mwOrder, "mw2:"+ev.Action)
			return next(r, ev)
		}
	}

	p := tui.NewProgram(
		tui.WithSource(src),
		tui.WithScreen(sim),
		tui.WithFPS(60),
		tui.WithMouse(true),
		tui.WithPaste(true),
		tui.WithAltScreen(true),
		tui.WithMiddleware(mw1, mw2),
		tui.WithHandlers(map[string]tui.ActionHandler{
			"fired": func(_ *tui.Runtime, payload any) error {
				if m, ok := payload.(map[string]any); ok {
					handledMsg.Store(m["msg"])
				}
				return nil
			},
		}),
		tui.WithStateObserver(func(key string, _, _ any) {
			observedKeys = append(observedKeys, key)
		}),
		tui.WithRendererFunc(func(screen tcell.Screen, rt *tui.Runtime, diagnostic string) {
			renderCalls.Add(1)
			rt.Draw(screen, diagnostic)
		}),
		tui.WithOnReady(func(_ *tui.Runtime) {
			close(ready)
		}),
	)

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()

	<-ready
	if err := p.Set("msg", "hello"); err != nil {
		t.Fatalf("p.Set failed: %v", err)
	}
	if err := p.Send("fire", map[string]any{"suffix": " world"}); err != nil {
		t.Fatalf("p.Send failed: %v", err)
	}
	if err := p.Patch("btn", map[string]any{"text": "Done"}); err != nil {
		t.Fatalf("p.Patch failed: %v", err)
	}
	if err := p.ExitAltScreen(); err != nil {
		t.Fatalf("p.ExitAltScreen failed: %v", err)
	}
	if err := p.EnterAltScreen(); err != nil {
		t.Fatalf("p.EnterAltScreen failed: %v", err)
	}
	p.Quit()

	if err := <-errCh; err != nil {
		t.Fatalf("Program.Run returned error: %v", err)
	}
	if got, _ := handledMsg.Load().(string); got != "hello world" {
		t.Fatalf("expected handledMsg 'hello world', got %q", got)
	}
	if len(mwOrder) != 2 || mwOrder[0] != "mw1:fired" || mwOrder[1] != "mw2:fired" {
		t.Fatalf("unexpected middleware order: %v", mwOrder)
	}
	if len(observedKeys) < 2 {
		t.Fatalf("expected state observer notifications, got %v", observedKeys)
	}
	if renderCalls.Load() < 2 {
		t.Fatalf("expected custom renderer to be invoked, got %d", renderCalls.Load())
	}
}

func TestPanicRecoveryRestoresTerminal(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 10)

	const src = `
local ui = require("ui")
return {
	view = ui.button{ id = "b", text = "Crash", on_click = "crash" },
	actions = {
		crash = function()
			host.dispatch("boom", {})
		end,
	},
}
`
	ready := make(chan struct{})
	p := tui.NewProgram(
		tui.WithSource(src),
		tui.WithScreen(sim),
		tui.WithOnReady(func(_ *tui.Runtime) { close(ready) }),
		tui.WithOnEvent(func(_ *tui.Runtime, ev tui.HostEvent) error {
			if ev.Action == "boom" {
				panic("simulated host handler explosion")
			}
			return nil
		}),
	)

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()
	<-ready
	_ = p.Send("crash", nil)

	err := <-errCh
	if !errors.Is(err, tui.ErrPanicRecovered) {
		t.Fatalf("expected ErrPanicRecovered, got: %v", err)
	}
	if !strings.Contains(err.Error(), "simulated host handler explosion") {
		t.Fatalf("expected panic message in error, got: %v", err)
	}
}

func TestInputFilterDropsAndTransformsEvents(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 5)

	const src = `
local ui = require("ui")
return {
	view = ui.input{ id = "inp", bind = "val" },
}
`
	var finalVal string
	ready := make(chan struct{})
	p := tui.NewProgram(
		tui.WithSource(src),
		tui.WithScreen(sim),
		tui.WithInputFilter(func(ev tcell.Event) tcell.Event {
			if k, ok := ev.(*tcell.EventKey); ok && k.Key() == tcell.KeyRune {
				if k.Rune() == 'x' {
					return nil
				}
				if k.Rune() == 'a' {
					return tcell.NewEventKey(tcell.KeyRune, 'A', tcell.ModNone)
				}
			}
			return ev
		}),
		tui.WithStateObserver(func(key string, _, newVal any) {
			if key == "val" {
				finalVal, _ = newVal.(string)
			}
		}),
		tui.WithOnReady(func(_ *tui.Runtime) { close(ready) }),
	)

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()
	<-ready

	sim.InjectKey(tcell.KeyRune, 'a', tcell.ModNone)
	sim.InjectKey(tcell.KeyRune, 'x', tcell.ModNone)
	sim.InjectKey(tcell.KeyRune, 'b', tcell.ModNone)
	time.Sleep(30 * time.Millisecond)
	p.Quit()

	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	if finalVal != "Ab" {
		t.Fatalf("expected filtered input 'Ab', got %q", finalVal)
	}
}

func TestClipboardCopyCutPasteAndOSC52(t *testing.T) {
	var oscBuf bytes.Buffer
	clip := tui.NewOSC52Clipboard(&oscBuf)

	r, err := tui.Load(`
local ui = require("ui")
return {
	view = ui.input{ id = "inp", bind = "text", text = "hello world" },
	actions = {
		set_clip = function(p) ui.clipboard_set(p.val) end,
		read_clip = function() ui.set("from_lua", ui.clipboard_get()) end,
	},
}
`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.SetClipboard(clip)

	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	got, err := clip.Read()
	if err != nil || got != "hello world" {
		t.Fatalf("expected clipboard 'hello world', got %q (%v)", got, err)
	}
	expectedOSC := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("hello world")) + "\x07"
	if oscBuf.String() != expectedOSC {
		t.Fatalf("expected OSC52 sequence %q, got %q", expectedOSC, oscBuf.String())
	}

	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlA, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlX, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if r.State("inp").Value != "" {
		t.Fatalf("expected empty input after Ctrl+X, got %q", r.State("inp").Value)
	}

	if err := r.Action("set_clip", map[string]any{"val": "pasted via lua"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlV, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if r.State("inp").Value != "pasted via lua" {
		t.Fatalf("expected 'pasted via lua' after Ctrl+V, got %q", r.State("inp").Value)
	}
	if err := r.Action("read_clip", nil); err != nil {
		t.Fatal(err)
	}
	if r.Model("from_lua") != "pasted via lua" {
		t.Fatalf("expected Lua clipboard_get 'pasted via lua', got %v", r.Model("from_lua"))
	}
}

func TestInlineModeAndDiffRendererConsistency(t *testing.T) {
	r, err := tui.Load(`
local ui = require("ui")
return {
	view = ui.column{
		id = "root",
		ui.text{ id = "t1", text = "Line 1" },
		ui.text{ id = "t2", text = "Line 2" },
		ui.text{ id = "t3", text = "Line 3" },
		ui.text{ id = "t4", text = "Line 4" },
	},
}
`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	r.SetInline(true, 2)
	if inline, h := r.Inline(); !inline || h != 2 || r.AltScreen() {
		t.Fatalf("unexpected inline state: inline=%v h=%d alt=%v", inline, h, r.AltScreen())
	}

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(20, 10)

	r.Draw(sim, "")
	c0, _, _, _ := sim.GetContent(0, 0)
	c2, _, _, _ := sim.GetContent(0, 2)
	if c0 != 'L' {
		t.Fatalf("expected 'L' at (0,0), got %q", c0)
	}
	if c2 == 'L' {
		t.Fatalf("expected row 2 to be clipped by InlineHeight=2, got %q", c2)
	}

	if err := r.Patch("t1", map[string]any{"text": "Updated"}); err != nil {
		t.Fatal(err)
	}
	r.Draw(sim, "")
	u0, _, _, _ := sim.GetContent(0, 0)
	if u0 != 'U' {
		t.Fatalf("expected 'U' at (0,0) after diff draw, got %q", u0)
	}
}

func TestWithHandlersIsolatesCallerMap(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 6)

	const src = `
local ui = require("ui")
return {
	view = ui.text{ id = "t", text = "ok" },
	actions = {
		trigger = function()
			host.dispatch("ping", {})
			host.dispatch("injected", {})
		end,
	},
}
`
	var origCalls, mutatedCalls, injectedCalls atomic.Int32
	origCalled := make(chan struct{}, 1)
	handlers := map[string]tui.ActionHandler{
		"ping": func(_ *tui.Runtime, _ any) error {
			if origCalls.Add(1) == 1 {
				origCalled <- struct{}{}
			}
			return nil
		},
	}
	ready := make(chan struct{})
	opt := tui.WithHandlers(handlers)

	handlers["ping"] = func(_ *tui.Runtime, _ any) error {
		mutatedCalls.Add(1)
		return nil
	}
	handlers["injected"] = func(_ *tui.Runtime, _ any) error {
		injectedCalls.Add(1)
		return nil
	}

	p := tui.NewProgram(
		tui.WithSource(src),
		tui.WithScreen(sim),
		opt,
		tui.WithMiddleware(func(next tui.EventHandler) tui.EventHandler {
			return func(r *tui.Runtime, ev tui.HostEvent) error {
				return next(r, ev)
			}
		}),
		tui.WithOnReady(func(_ *tui.Runtime) { close(ready) }),
	)

	handlers["ping"] = func(_ *tui.Runtime, _ any) error {
		mutatedCalls.Add(1)
		return nil
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()
	<-ready

	if err := p.Send("trigger", nil); err != nil {
		t.Fatalf("p.Send failed: %v", err)
	}
	select {
	case <-origCalled:
	case <-time.After(time.Second):
		p.Quit()
		t.Fatal("original host handler did not run")
	}
	p.Quit()

	if err := <-errCh; err != nil {
		t.Fatalf("Program.Run failed: %v", err)
	}
	if origCalls.Load() != 1 || mutatedCalls.Load() != 0 || injectedCalls.Load() != 0 {
		t.Fatalf("expected isolated handler snapshot (orig=1, mutated=0, injected=0), got orig=%d mutated=%d injected=%d",
			origCalls.Load(), mutatedCalls.Load(), injectedCalls.Load())
	}
}

func TestWithHandlersAndWithOnEventChainInAnyOrder(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 6)

	const src = `
local ui = require("ui")
return {
	view = ui.text{ id = "t", text = "ok" },
	actions = {
		trigger = function()
			host.dispatch("ping", {})
			host.dispatch("fallback", {})
		end,
	},
}
`
	var pingCalls, fallbackCalls atomic.Int32
	ready := make(chan struct{})

	p := tui.NewProgram(
		tui.WithSource(src),
		tui.WithScreen(sim),
		tui.WithHandlers(map[string]tui.ActionHandler{
			"ping": func(_ *tui.Runtime, _ any) error {
				pingCalls.Add(1)
				return nil
			},
		}),
		tui.WithOnEvent(func(_ *tui.Runtime, ev tui.HostEvent) error {
			if ev.Action == "fallback" {
				fallbackCalls.Add(1)
			}
			return nil
		}),
		tui.WithMiddleware(func(next tui.EventHandler) tui.EventHandler {
			return func(r *tui.Runtime, ev tui.HostEvent) error {
				return next(r, ev)
			}
		}),
		tui.WithOnReady(func(_ *tui.Runtime) { close(ready) }),
	)

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()
	<-ready

	if err := p.Send("trigger", nil); err != nil {
		t.Fatalf("p.Send failed: %v", err)
	}
	p.Quit()

	if err := <-errCh; err != nil {
		t.Fatalf("Program.Run failed: %v", err)
	}
	if pingCalls.Load() != 1 || fallbackCalls.Load() != 1 {
		t.Fatalf("expected both WithHandlers and WithOnEvent to run (ping=1, fallback=1), got ping=%d fallback=%d",
			pingCalls.Load(), fallbackCalls.Load())
	}
}

func TestProgramPreservesGoActionsAndMiddlewaresTogether(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 6)

	var (
		actionCalls atomic.Int32
		mwCalls     atomic.Int32
	)
	ready := make(chan struct{})
	mwDone := make(chan struct{})

	root := tui.Column().Add(
		tui.Button("Go").SetID("btn").OnClick("direct"),
	)

	p := tui.NewProgram(
		tui.WithView(root),
		tui.WithScreen(sim),
		tui.WithAction("direct", func(r *tui.Runtime, _ any) error {
			actionCalls.Add(1)
			r.Emit("notified", map[string]any{"ok": true})
			return nil
		}),
		tui.WithAction("fail", func(r *tui.Runtime, _ any) error {
			if err := r.Set("leaked", "bad"); err != nil {
				return err
			}
			return errors.New("boom")
		}),
		tui.WithMiddleware(func(next tui.EventHandler) tui.EventHandler {
			return func(r *tui.Runtime, ev tui.HostEvent) error {
				mwCalls.Add(1)
				err := next(r, ev)
				if ev.Action == "notified" {
					select {
					case <-mwDone:
					default:
						close(mwDone)
					}
				}
				return err
			}
		}),
		tui.WithOnReady(func(_ *tui.Runtime) { close(ready) }),
	)

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()
	<-ready

	if err := p.Send("fail", nil); err == nil {
		t.Fatal("expected fail GoAction to return error")
	}
	if err := p.Send("direct", nil); err != nil {
		t.Fatalf("p.Send(direct) failed: %v", err)
	}
	select {
	case <-mwDone:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for middleware dispatch")
	}
	p.Quit()

	if err := <-errCh; err != nil {
		t.Fatalf("Program.Run failed: %v", err)
	}
	if actionCalls.Load() != 1 || mwCalls.Load() != 1 {
		t.Fatalf("expected actionCalls=1 and mwCalls=1, got action=%d mw=%d", actionCalls.Load(), mwCalls.Load())
	}
}

func TestProgramReloadPreservesPureGoViewFuncAndStaticView(t *testing.T) {
	for _, reactive := range []bool{true, false} {
		sim := tcell.NewSimulationScreen("UTF-8")
		if err := sim.Init(); err != nil {
			t.Fatal(err)
		}
		sim.SetSize(40, 6)

		ready := make(chan struct{})
		var opts []tui.Option
		if reactive {
			opts = append(opts, tui.WithViewFunc(func(rt *tui.Runtime) *tui.Node {
				return tui.Textf("N=%d", rt.Int("n")).SetID("lbl")
			}))
		} else {
			opts = append(opts, tui.WithView(tui.Text("Static").SetID("lbl")))
		}
		opts = append(opts,
			tui.WithScreen(sim),
			tui.WithState("n", 7),
			tui.WithOnReady(func(_ *tui.Runtime) { close(ready) }),
		)
		p := tui.NewProgram(opts...)
		errCh := make(chan error, 1)
		go func() {
			errCh <- p.Run()
		}()
		<-ready

		if err := p.Reload(); err != nil {
			t.Fatalf("Reload(reactive=%v) failed: %v", reactive, err)
		}
		sim.InjectKey(tcell.KeyF5, 0, tcell.ModNone)
		if err := p.Set("n", 9); err != nil {
			t.Fatalf("Set after F5 reload(reactive=%v) failed: %v", reactive, err)
		}
		p.Quit()
		if err := <-errCh; err != nil {
			t.Fatalf("Program.Run(reactive=%v) error: %v", reactive, err)
		}
	}
}

func TestProgramSingleRunAndNonBlockingControl(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 6)

	var p *tui.Program
	updated := make(chan struct{})
	p = tui.NewProgram(
		tui.WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			return tui.Textf("S=%s", rt.String("s")).SetID("lbl")
		}),
		tui.WithScreen(sim),
		tui.WithState("s", "init"),
		tui.WithStateObserver(func(key string, _, newVal any) {
			if key == "s" && newVal == "from_ready" {
				close(updated)
			}
		}),
		tui.WithOnReady(func(_ *tui.Runtime) {
			if err := p.PostSet("s", "from_ready"); err != nil {
				t.Errorf("PostSet from OnReady failed: %v", err)
			}
		}),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := p.SetContext(ctx, "s", "never"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded before Run, got %v", err)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.Run()
	}()

	select {
	case <-updated:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for PostSet from OnReady")
	}

	if err := p.Run(); err == nil {
		t.Fatal("expected second Run() to fail")
	}

	p.Quit()
	if err := <-errCh; err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if err := p.PostSet("s", "after_stop"); err == nil {
		t.Fatal("expected PostSet after stop to fail")
	}
}

func TestReactiveModeRejectsPatchAndConflictingSources(t *testing.T) {
	rt, err := tui.LoadViewFunc(func(_ *tui.Runtime) *tui.Node {
		return tui.Text("reactive").SetID("lbl")
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	if err := rt.Patch("lbl", map[string]any{"text": "imperative"}); err == nil {
		t.Fatal("expected Patch in ViewFunc mode to fail")
	}
	if err := rt.Replace("lbl", tui.Text("x")); err == nil {
		t.Fatal("expected Replace in ViewFunc mode to fail")
	}

	p := tui.NewProgram(
		tui.WithViewFunc(func(_ *tui.Runtime) *tui.Node { return tui.Text("a") }),
		tui.WithView(tui.Text("b")),
	)
	if err := p.Run(); err == nil {
		t.Fatal("expected conflicting view sources to fail")
	}
}

func TestProgramSetAndRequestRenderAfterQuit(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(40, 10)

	ready := make(chan struct{})
	draws := make(chan struct{}, 8)
	var p *tui.Program
	p = tui.NewProgram(
		tui.WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			return tui.Textf("tick=%d", rt.Int("tick")).SetID("lbl")
		}),
		tui.WithScreen(sim),
		tui.WithState("tick", 0),
		tui.WithRendererFunc(func(screen tcell.Screen, rt *tui.Runtime, diagnostic string) {
			rt.Draw(screen, diagnostic)
			select {
			case draws <- struct{}{}:
			default:
			}
		}),
		tui.WithOnReady(func(_ *tui.Runtime) {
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

	if err := p.RequestRender(); err != nil {
		t.Fatalf("RequestRender while running failed: %v", err)
	}
	select {
	case <-draws:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for RequestRender draw")
	}

	stopTicker := make(chan struct{})
	tickerDone := make(chan error, 1)
	go func() {
		ticker := time.NewTicker(2 * time.Millisecond)
		defer ticker.Stop()
		for i := 1; ; i++ {
			select {
			case <-stopTicker:
				tickerDone <- nil
				return
			case <-ticker.C:
				if err := p.Set("tick", i); err != nil {
					tickerDone <- err
					return
				}
			}
		}
	}()

	p.Quit()
	if err := <-errCh; err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	select {
	case err := <-tickerDone:
		if err == nil || err.Error() != "program stopped" {
			t.Fatalf("expected ticker Set to stop with 'program stopped', got %v", err)
		}
	case <-time.After(2 * time.Second):
		close(stopTicker)
		t.Fatal("ticker Set blocked after Program.Run exited")
	}

	setDone := make(chan error, 1)
	go func() {
		setDone <- p.Set("tick", 999)
	}()
	select {
	case err := <-setDone:
		if err == nil || err.Error() != "program stopped" {
			t.Fatalf("expected Set after stop to return 'program stopped', got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Set blocked after Program.Run exited")
	}

	if err := p.RequestRender(); err == nil || err.Error() != "program stopped" {
		t.Fatalf("expected RequestRender after stop to return 'program stopped', got %v", err)
	}
}

func TestProgramRejectsSandboxBeforeLaunch(t *testing.T) {
	appFile := filepath.Join(t.TempDir(), "app.lua")
	if err := os.WriteFile(appFile, []byte(`local ui=require('ui'); return {view=ui.text{id='t',text='ok'}}`), 0600); err != nil {
		t.Fatal(err)
	}
	p := tui.NewProgram(tui.WithAppFile(appFile), tui.WithSandbox(), tui.WithCheck())
	err := p.Run()
	if err == nil || !strings.Contains(err.Error(), "cannot serialize") {
		t.Fatalf("expected Program + WithSandbox to fail upfront with cannot serialize error, got: %v", err)
	}
}
