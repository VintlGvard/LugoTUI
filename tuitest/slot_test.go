package tuitest

import (
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI"
	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotHybridSlotLifecycle(t *testing.T) {
	const source = `
local function region(content)
  return ui.column { id="region", content }
end
local function slot()
  return ui.slot("native", {width=24, padding=1})
end
return {
  view=ui.column {
    id="root", ui.button {id="base", text="Open Go dialog", on_click="open"},
    ui.text {id="status", bind="status"}, region(slot())
  },
  actions={
    open=function() ui.patch("dialog", {hidden=false}); ui.focus("editor") end,
    close=function()
      ui.set("status", ui.get("shared"))
      ui.patch("dialog", {hidden=true})
    end,
    move=function()
      ui.replace("region", ui.column {id="region", ui.text {text="Moved"}, slot()})
    end,
    unmount=function() ui.replace("region", region(ui.text {text="Empty"})) end,
    mount=function() ui.replace("region", region(slot())) end,
    invalid=function()
      ui.set("status", "must not commit")
      ui.replace("region", ui.column {id="region", slot(), slot()})
    end
  }
}`
	var builds atomic.Int32
	var emitted atomic.Int32
	goErr := errors.New("Go slot event failed")
	slot := lugotui.WithSlot("native", func(rt *lugotui.Runtime) *lugotui.Node {
		builds.Add(1)
		return tui.Column(
			tui.Input("", "Local value").SetID("local"),
			tui.Button("Publish").SetID("publish").OnClickErr(func() error {
				rt.Emit("published", nil)
				return rt.Set("status", "from Go")
			}),
			tui.Modal("dialog", "Go dialog", tui.Input("shared").SetID("editor")).
				Layer(tui.LayerDialog).Hidden(true).OnClose("close"),
			tui.Button("Fail").SetID("fail").OnClickErr(func() error {
				rt.Emit("published", nil)
				if err := rt.Set("status", "must not commit"); err != nil {
					return err
				}
				return goErr
			}),
			tui.Timer(250).Focusable(false).Running(true).OnTimeoutDo(func() { rt.Emit("published", nil) }),
		)
	})
	p := New(t, WithSize(48, 16), WithFPS(100), WithClock(tui.NewVirtualClock(time.Time{})),
		WithSource(source), WithState("status", "initial"), WithProgramOption(slot),
		WithOnEvent(func(_ *tui.Runtime, ev tui.HostEvent) error {
			if ev.Action == "published" {
				emitted.Add(1)
			}
			return nil
		}),
	)
	send := func(name string) {
		t.Helper()
		if err := p.Program().Send(name, nil); err != nil {
			t.Fatal(err)
		}
		p.Drain()
	}
	p.AssertFocus("base")
	if bounds, ok := p.Bounds("slot.native"); !ok || bounds.W != 24 {
		t.Fatalf("slot bounds: %+v, present=%t", bounds, ok)
	}
	p.Press("tab")
	p.AssertFocus("local")
	p.Press("x")
	send("move")
	p.Resize(52, 18)
	p.Advance(200 * time.Millisecond)
	if emitted.Load() != 0 {
		t.Fatal("Go timer fired before its deadline")
	}
	p.Advance(100 * time.Millisecond)
	if emitted.Load() != 1 {
		t.Fatal("Go timer did not fire on the shared virtual clock")
	}
	p.AssertFocus("local")
	if !strings.Contains(p.Text(), "x") || !strings.Contains(p.Text(), "Moved") || builds.Load() != 1 {
		t.Fatalf("reorder/resize lost state or rebuilt a slot (builds=%d):\n%s", builds.Load(), p.Text())
	}
	p.Click("base")
	p.AssertFocus("editor")
	p.Type("界")
	p.Press("esc")
	p.AssertFocus("base")
	if p.Visible("dialog") || !strings.Contains(p.Text(), "界") {
		t.Fatal("Lua close action did not observe the bound Go input or hide the modal")
	}
	p.Click("publish")
	if !strings.Contains(p.Text(), "from Go") || emitted.Load() != 2 {
		t.Fatalf("Go action did not commit to Lua view: events=%d\n%s", emitted.Load(), p.Text())
	}
	before := p.Revision()
	if err := p.Program().Send("__inline:fail:on_click", nil); !errors.Is(err, goErr) {
		t.Fatalf("Go action error: %v", err)
	}
	if err := p.Program().Send("invalid", nil); err == nil || !strings.Contains(err.Error(), "duplicate slot") {
		t.Fatalf("duplicate slot error: %v", err)
	}
	p.Drain()
	if p.Revision() != before || emitted.Load() != 2 || !strings.Contains(p.Text(), "from Go") {
		t.Fatalf("failed transaction published changes: events=%d\n%s", emitted.Load(), p.Text())
	}
	send("unmount")
	if _, ok := p.Bounds("slot.native"); ok {
		t.Fatal("unmounted slot still has bounds")
	}
	if err := p.Program().Send("__inline:publish:on_click", nil); err == nil {
		t.Fatal("unmounted callback was still dispatchable")
	}
	send("mount")
	if !strings.Contains(p.Text(), "Local value") || builds.Load() != 2 {
		t.Fatalf("remount did not reset local state (builds=%d):\n%s", builds.Load(), p.Text())
	}
}

func TestLoadRejectsUnknownSlot(t *testing.T) {
	_, err := tui.Load(`return {view=ui.slot("missing")}`)
	if err == nil || !strings.Contains(err.Error(), `unknown slot "missing"`) {
		t.Fatalf("unknown slot diagnostic: %v", err)
	}
}

func TestSlotOptionRequiresTrustedLuaHost(t *testing.T) {
	slot := tui.WithSlot("native", func(*tui.Runtime) *tui.Node { return tui.Text("native") })
	_, err := tui.LoadView(tui.Text("Go view"), slot)
	if err == nil || !strings.Contains(err.Error(), "Lua view source") {
		t.Fatalf("slot option accepted by pure Go loader: %v", err)
	}
	err = lugotui.RunSource(`return {view=ui.slot("native")}`, slot, tui.WithSandbox())
	if err == nil || !strings.Contains(err.Error(), "sandbox cannot serialize Go slot builders") {
		t.Fatalf("sandbox accepted slot option: %v", err)
	}
	err = lugotui.RunSource(`return {view=ui.slot("native")}`, tui.WithSlot("native", nil), tui.WithCheck())
	if err == nil || !strings.Contains(err.Error(), "nil builder") {
		t.Fatalf("nil slot builder accepted: %v", err)
	}
}
