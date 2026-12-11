package tuitest

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotToastStackExpiresAndDismisses(t *testing.T) {
	p := New(t, WithSize(42, 9), WithClock(tui.NewVirtualClock(time.Time{})), WithSource(`return {view=ui.column {
  ui.button {id="editor", text="Keep focus"},
  ui.toast_host {id="notices",
    ui.toast {id="short", text="Short notice", ttl=100, severity="warn"},
    ui.toast {id="long", text="Persistent notice", ttl=0, severity="info"},
  },
}}`))
	p.AssertFocus("editor")
	p.AssertContains("Short notice")
	p.AssertContains("Persistent notice")
	if strings.Index(p.Text(), "Short notice") >= strings.Index(p.Text(), "Persistent notice") {
		t.Fatalf("unexpected stack order: %q", p.Text())
	}
	p.Advance(50 * time.Millisecond)
	p.AssertContains("Short notice")
	p.Advance(80 * time.Millisecond)
	if strings.Contains(p.Text(), "Short notice") {
		t.Fatal("expired toast is still visible")
	}
	p.Resize(32, 8)
	p.Click("long")
	if strings.Contains(p.Text(), "Persistent notice") {
		t.Fatal("dismissed toast is still visible")
	}
	p.AssertFocus("editor")
}

func TestPilotToastStaysBelowCriticalModal(t *testing.T) {
	view := tui.Column(
		tui.Button("Back").SetID("back"),
		tui.ToastHost(tui.Toast("notice", "Saved successfully", "success").TTL(0)).SetID("toasts"),
		tui.Modal("critical", "Critical", tui.Button("Close", "close").SetID("close")).Layer(tui.LayerCritical).Absolute(0, 5).Size(42, 4),
	)
	p := New(t, WithView(view), WithSize(42, 9), WithClock(tui.NewVirtualClock(time.Time{})),
		WithAction("close", func(rt *tui.Runtime, _ any) error {
			return rt.Patch("critical", map[string]any{"hidden": true})
		}))
	p.AssertFocus("close")
	if strings.Contains(p.Text(), "Saved successfully") {
		t.Fatal("toast painted over the critical modal")
	}
	p.Click("close")
	p.AssertContains("Saved successfully")
	p.Click("notice")
	p.AssertFocus("back")
	if strings.Contains(p.Text(), "Saved successfully") {
		t.Fatal("toast did not dismiss")
	}
}
