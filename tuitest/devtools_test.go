package tuitest

import (
	"strings"
	"testing"
	"time"

	lugo "github.com/VintlGvard/LugoTUI"
)

func TestPilotDevToolsOptIn(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []lugo.Option
		key  string
	}{
		{name: "default off", key: "F12"},
		{name: "default key", opts: []lugo.Option{lugo.WithDevTools()}, key: "F12"},
		{name: "custom key", opts: []lugo.Option{lugo.WithDevToolsKey("Alt+F11")}, key: "Alt+F11"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := New(t, WithView(lugo.Text("app marker")), WithProgramOption(tc.opts...))
			before := p.Text()
			if strings.Contains(before, "DevTools") {
				t.Fatal("inspector must start closed")
			}
			p.Press(tc.key)
			if got := strings.Contains(p.Text(), "DevTools"); got != (len(tc.opts) > 0) {
				t.Fatalf("toggle produced unexpected screen:\n%s", p.Text())
			}
			draws := p.DrawCount()
			p.Advance(time.Hour)
			if p.DrawCount() != draws {
				t.Fatal("idle inspector caused a redraw")
			}
			p.Press(tc.key)
			if after := p.Text(); after != before {
				t.Fatalf("toggle did not restore the frame:\n%s", after)
			}
		})
	}
}

func TestPilotDevToolsYieldsToKeysAndPreservesModalFocus(t *testing.T) {
	app := lugo.Box(
		lugo.Button("Base", "unexpected").SetID("base"),
		lugo.Modal("dialog", "App modal",
			lugo.Input("value").SetID("active").Key("F12", "bound"),
			lugo.Button("Other", "unexpected").SetID("other"),
		).Size(30, 8).CloseOnEsc(true),
	)
	p := New(t, WithView(app), WithProgramOption(lugo.WithDevTools()),
		WithAction("bound", func(rt *lugo.Runtime, _ any) error { return rt.Set("value", "binding ran") }),
		WithAction("unexpected", func(rt *lugo.Runtime, _ any) error { return rt.Quit() }))
	p.AssertFocus("active")
	p.Press("F12")
	if frame := p.Text(); strings.Contains(frame, "DevTools") || !strings.Contains(frame, "binding ran") {
		t.Fatalf("application binding lost precedence:\n%s", frame)
	}
	p.Press("Tab")
	p.AssertFocus("other")
	before := p.Text()
	p.Press("F12")
	if !strings.Contains(p.Text(), "DevTools") {
		t.Fatal("unbound toggle did not open above app modal")
	}
	p.Click("other")
	p.Press("Tab", "Enter")
	p.Paste("not for application")
	p.AssertFocus("other")
	p.Press("Esc")
	if p.Text() != before {
		t.Fatalf("closing DevTools changed the app modal:\n%s", p.Text())
	}
	p.AssertFocus("other")
	p.Press("Esc")
	p.AssertFocus("base")
}

func TestPilotDevToolsPreservesPendingChord(t *testing.T) {
	timeout := 200 * time.Millisecond
	p := New(t, WithView(lugo.Box(lugo.Text("").Bind("status")).Key("g F12", "ran").Key("h F11", "ran")),
		WithProgramOption(lugo.WithDevTools(), lugo.WithLeader("space", timeout)),
		WithAction("ran", func(rt *lugo.Runtime, _ any) error { return rt.Set("status", "chord ran") }))
	p.Press("g F12")
	if p.PendingChord() != "" || !strings.Contains(p.Text(), "chord ran") || strings.Contains(p.Text(), "DevTools") {
		t.Fatal("an application chord that uses the toggle key must still run")
	}
	p.Press("h")
	if p.PendingChord() != "h" {
		t.Fatal("expected app chord prefix")
	}
	p.Press("F12")
	if p.PendingChord() != "h" || !strings.Contains(p.Text(), "DevTools") {
		t.Fatal("opening DevTools lost the pending app chord")
	}
	p.Advance(timeout)
	if p.PendingChord() != "" {
		t.Fatal("normal chord deadline must still apply with DevTools open")
	}
}
