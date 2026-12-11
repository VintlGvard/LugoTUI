package tuitest

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

const atomicReloadApp = `
local label = require('label')
local count = 0
return {
  view=ui.column{ui.text{id='label',text=label}, ui.input{id='draft',bind='draft'}, ui.slot('native')},
  actions={bump=function()
    count = count + 1
    ui.patch('label', {text=label .. ':' .. count})
  end}
}
`

func TestAtomicHotReloadPreservesCommittedApp(t *testing.T) {
	dir := t.TempDir()
	writeReloadFile(t, dir, "app.lua", atomicReloadApp)
	writeReloadFile(t, dir, "label.lua", `return 'old label'`)
	var hostCalls atomic.Int32
	clipboard := &reloadClipboard{}
	p := New(t, WithAppFile("app.lua"), WithSize(160, 12), WithClipboard(clipboard),
		WithProgramOption(tui.WithLuaRoot(dir), tui.WithHotReloadInterval(0),
			tui.WithSlot("native", func(*tui.Runtime) *tui.Node { return tui.Text("native slot") })),
		WithOnEvent(func(_ *tui.Runtime, _ tui.HostEvent) error {
			hostCalls.Add(1)
			return nil
		}))
	p.AssertFocus("draft")
	p.Type("состояние")

	failures := []struct{ source, diagnostic string }{
		{`return !!!`, "Invalid token"},
		{`ui.clipboard_get(); ui.set('draft','rejected'); host.dispatch('leak'); error('init fault')`, "init fault"},
		{`while true do end`, "deadline exceeded"},
		{`return {view=ui.text{text=require('missing')}}`, "missing"},
		{`return {view=ui.slot('unknown')}`, "unknown slot"},
		{`for i=1,1025 do ui.set('key_'..i, i) end; return {view=ui.text{text='invalid model'}}`, "model"},
	}
	for _, failure := range failures {
		writeReloadFile(t, dir, "app.lua", failure.source)
		if err := p.Program().Reload(); err == nil || !strings.Contains(err.Error(), failure.diagnostic) {
			t.Fatalf("reload error = %v, want %q", err, failure.diagnostic)
		}
		p.Drain()
		p.AssertContains("old label")
		p.AssertContains("native slot")
		p.AssertContains("состояние")
		p.AssertFocus("draft")
	}
	if got := clipboard.reads.Load(); got != 0 {
		t.Fatalf("rejected initialization read the host clipboard %d times", got)
	}
	if got := hostCalls.Load(); got != 0 {
		t.Fatalf("rejected initialization dispatched %d host events", got)
	}
	for _, rendered := range []string{"old label:1", "old label:2"} {
		if err := p.Program().Send("bump", nil); err != nil {
			t.Fatal(err)
		}
		p.Drain()
		p.AssertContains(rendered)
	}

	writeReloadFile(t, dir, "app.lua", atomicReloadApp)
	writeReloadFile(t, dir, "label.lua", `return 'new label'`)
	if err := p.Program().Reload(); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	p.AssertContains("new label")
	p.AssertNotContains("old label")
	p.AssertContains("состояние")
	p.AssertFocus("draft")
	if err := p.Program().Send("bump", nil); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	p.AssertContains("new label:1")
}

func TestAtomicHotReloadRejectsSourceChangedDuringBuild(t *testing.T) {
	dir := t.TempDir()
	writeReloadFile(t, dir, "app.lua", atomicReloadApp)
	label := writeReloadFile(t, dir, "label.lua", `return 'old label'`)
	var mutate atomic.Bool
	p := New(t, WithAppFile("app.lua"), WithProgramOption(tui.WithLuaRoot(dir), tui.WithHotReloadInterval(0),
		tui.WithSlot("native", func(*tui.Runtime) *tui.Node {
			if mutate.Swap(false) {
				if err := os.WriteFile(label, []byte(`return 'newest label'`), 0600); err != nil {
					panic(err)
				}
			}
			return tui.Text("native slot")
		})))
	writeReloadFile(t, dir, "label.lua", `return 'unstable label'`)
	mutate.Store(true)
	if err := p.Program().Reload(); err == nil || !strings.Contains(err.Error(), "changed while building") {
		t.Fatalf("source changed during build: %v", err)
	}
	p.Drain()
	p.AssertContains("old label")
	p.AssertNotContains("unstable label")
	if err := p.Program().Reload(); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	p.AssertContains("newest label")
}

type reloadClipboard struct {
	reads   atomic.Int32
	started chan context.Context
}

func (c *reloadClipboard) Read() (string, error) {
	c.reads.Add(1)
	return "host clipboard", nil
}

func (c *reloadClipboard) Write(string) error { return nil }

func (c *reloadClipboard) ReadContext(ctx context.Context) (string, error) {
	c.started <- ctx
	<-ctx.Done()
	return "", ctx.Err()
}

func (c *reloadClipboard) WriteContext(context.Context, string) error { return nil }

func TestAtomicHotReloadCancelsPendingPasteOnlyOnCommit(t *testing.T) {
	dir := t.TempDir()
	const source = `return {view=ui.input{id='draft',bind='draft'}}`
	app := writeReloadFile(t, dir, "app.lua", source)
	clipboard := &reloadClipboard{started: make(chan context.Context, 1)}
	p := New(t, WithAppFile(app), WithClipboard(clipboard), WithProgramOption(tui.WithHotReloadInterval(0)))
	p.Press("Ctrl+V")
	var readCtx context.Context
	select {
	case readCtx = <-clipboard.started:
	case <-time.After(2 * time.Second):
		t.Fatal("clipboard did not start")
	}
	writeReloadFile(t, dir, "app.lua", `return !`)
	if err := p.Program().Reload(); err == nil {
		t.Fatal("invalid source committed")
	}
	if err := readCtx.Err(); err != nil {
		t.Fatalf("failed reload cancelled the live paste: %v", err)
	}
	writeReloadFile(t, dir, "app.lua", source)
	if err := p.Program().Reload(); err != nil {
		t.Fatal(err)
	}
	if err := readCtx.Err(); err != context.Canceled {
		t.Fatalf("committed reload left the old paste active: %v", err)
	}
}

func TestAtomicHotReloadRepeatedGenerationsReleaseResources(t *testing.T) {
	for _, mode := range []struct{ name, app string }{
		{"retained", `return {view=ui.column{ui.text{text=require('label')},ui.slot('native')}}`},
		{"reactive", `
local label = require('label')
return {styles={title={bold=true}}, render=function()
  return ui.column{ui.text{text=label,style='title'}, ui.memo('native', function() return ui.slot('native') end)}
end}
`},
	} {
		t.Run(mode.name, func(t *testing.T) { repeatedReloadResourceCheck(t, mode.app) })
	}
}

func repeatedReloadResourceCheck(t *testing.T, app string) {
	t.Helper()
	dir := t.TempDir()
	writeReloadFile(t, dir, "app.lua", app)
	writeReloadFile(t, dir, "label.lua", `return 'working'`)
	initialFDs, fdErr := os.ReadDir("/proc/self/fd")
	p := New(t, WithAppFile("app.lua"), WithProgramOption(tui.WithLuaRoot(dir),
		tui.WithSlot("native", func(*tui.Runtime) *tui.Node { return tui.Text("native slot") })))
	runningGoroutines := runtime.NumGoroutine()
	runningFDs, _ := os.ReadDir("/proc/self/fd")
	for i := range 100 {
		writeReloadFile(t, dir, "label.lua", `error('rejected module')`)
		if err := p.Program().Reload(); err == nil {
			t.Fatalf("generation %d committed a broken module", i)
		}
		writeReloadFile(t, dir, "label.lua", fmt.Sprintf(`return 'generation %d'`, i))
		if err := p.Program().Reload(); err != nil {
			t.Fatalf("generation %d: %v", i, err)
		}
	}
	p.Drain()
	p.AssertContains("generation 99")
	if count := p.Clock().PendingCount(); count != 1 {
		t.Fatalf("expected one watcher: %d scheduled timers", count)
	}
	if count := runtime.NumGoroutine(); count > runningGoroutines {
		t.Fatalf("goroutines grew after 100 reloads: %d -> %d", runningGoroutines, count)
	}
	if fdErr == nil {
		fds, err := os.ReadDir("/proc/self/fd")
		if err != nil || len(fds) != len(runningFDs) {
			t.Fatalf("file descriptors after 100 reloads: %d -> %d (%v)", len(runningFDs), len(fds), err)
		}
	}
	p.Close()
	if count := p.Clock().PendingCount(); count != 0 {
		t.Fatalf("watcher left %d timers after shutdown", count)
	}
	if fdErr == nil {
		fds, err := os.ReadDir("/proc/self/fd")
		if err != nil || len(fds) != len(initialFDs) {
			t.Fatalf("file descriptors after shutdown: %d -> %d (%v)", len(initialFDs), len(fds), err)
		}
	}
}
