package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	lugo "github.com/VintlGvard/LugoTUI"
	"github.com/VintlGvard/LugoTUI/tuitest"
	"github.com/gdamore/tcell/v2"
)

func startHarbor(t *testing.T, hybrid bool, command func() (*exec.Cmd, error), opts ...lugo.Option) *tuitest.Pilot {
	t.Helper()
	return tuitest.New(t, tuitest.WithSize(100, 24), tuitest.WithProgramFactory(func(harness ...lugo.Option) *lugo.Program {
		return newHarborProgram(hybrid, command, append(opts, harness...)...)
	}))
}

func TestHarborWorkspace(t *testing.T) {
	for _, mode := range []struct {
		name   string
		hybrid bool
	}{{"go", false}, {"hybrid", true}} {
		t.Run(mode.name, func(t *testing.T) {
			p := startHarbor(t, mode.hybrid, nil)
			p.AssertFocus("draft")
			p.AssertContains("HARBOR LOG")
			p.AssertContains("Field log")
			p.AssertVisible("signals-diff")
			p.Press("Enter")
			p.AssertContains("Enter a note first")
			p.Paste("Pier 界")
			p.Press("Ctrl+J")
			p.Paste("All clear")
			p.AssertContains("Pier 界\nAll clear")
			p.Press("Enter")
			p.AssertContains("Note logged")
			p.AssertContains("Latest: Pier 界")
			p.Advance(3 * time.Second)
			p.AssertNotContains("Note logged")

			p.Hover("commands")
			p.Advance(550 * time.Millisecond)
			p.AssertContains("Search local actions")
			p.AssertFocus("draft")
			p.Press("F2")
			p.AssertFocus("palette/commands")
			p.Advance(300 * time.Millisecond)
			p.Paste("no-such-command")
			p.AssertContains("No matching commands")
			p.Press("Ctrl+U")
			p.Paste("replay")
			p.Press("Enter")
			p.AssertFocus("draft")
			p.AssertContains("Receiving report")
			p.AssertNotContains("Watch complete")
			p.Advance(time.Second)
			p.AssertContains("Tide window")
			p.AssertNotContains("Watch complete")
			p.Resize(42, 8)
			p.AssertContains("HARBOR LOG")
			p.AssertVisible("draft")
			p.Resize(100, 24)
			for range 5 {
				p.Advance(time.Second)
			}
			p.AssertContains("Watch complete")
			p.AssertContains("Report received")
			p.Press("F4")
			p.AssertContains("Receiving report")
			p.AssertNotContains("Watch complete")
		})
	}
}

func TestHarborOverlaysAndSplit(t *testing.T) {
	p := startHarbor(t, false, nil)
	p.Click("revision-kind")
	trigger, _ := p.Bounds("revision-kind")
	popup, ok := p.Bounds(p.Focus())
	if !ok || popup.X != trigger.X || popup.Y != trigger.Y+trigger.H {
		t.Fatalf("focused popup %q %+v is not anchored below trigger %+v", p.Focus(), popup, trigger)
	}
	p.AssertContains("Buoy source")
	p.AssertHidden("signals-code")
	p.Press("Down", "Enter")
	p.AssertVisible("signals-code")
	p.AssertHidden("signals-diff")
	p.AssertFocus("revision-kind")
	left, ok := p.Bounds("report-pane")
	if !ok {
		t.Fatal("report pane has no bounds")
	}
	x, y := left.X+left.W, left.Y+left.H/2
	p.Drag(x, y, x+7, y)
	if after, _ := p.Bounds("report-pane"); after.W != left.W+7 {
		t.Fatalf("dragged split width = %d, want %d", after.W, left.W+7)
	}
	p.Click("draft")
	p.Press("F3")
	if p.PendingChord() == "" {
		t.Fatal("missing pending F3 chord")
	}
	p.Press("r")
	p.AssertFocus("handoff-check")
	p.Press("Enter")
	p.AssertFocus("terminal-confirm/cancel")
	p.ClickAt(99, 0)
	p.AssertHidden("terminal-confirm")
	p.AssertFocus("handoff-check")
	p.Press("Enter", "Escape")
	p.AssertFocus("handoff-check")
	p.ClickAt(99, 0)
	p.AssertHidden("handoff")
	p.AssertFocus("draft")
}

func TestHarborTerminalRoundTrip(t *testing.T) {
	for _, probe := range []struct {
		mode, status string
	}{{"fail", "Terminal check failed; retry from Handoff"}, {"pass", "Terminal restored"}} {
		t.Run(probe.mode, func(t *testing.T) {
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			outcome := make(chan struct{}, 1)
			p := startHarbor(t, true, func() (*exec.Cmd, error) {
				cmd := exec.Command(exe, "-test.v", "-test.run=^TestHarborProbeChild$")
				cmd.Env = append(os.Environ(), "HARBOR_TEST_PROBE="+probe.mode)
				cmd.Stdout, cmd.Stderr = &output, &output
				return cmd, nil
			}, lugo.WithStateObserver(func(key string, _, value any) {
				if text, ok := value.(string); key == "status" && ok && strings.HasPrefix(text, probe.status) {
					outcome <- struct{}{}
				}
			}))
			p.Press("F3", "r", "Enter")
			p.Advance(300 * time.Millisecond)
			p.Press("Tab")
			p.AssertFocus("terminal-confirm/confirm")
			if err := p.Screen().PostEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)); err != nil {
				t.Fatal(err)
			}
			select {
			case <-outcome:
			case <-time.After(10 * time.Second):
				t.Fatalf("terminal check did not finish: %s", p.Text())
			}
			if !strings.Contains(output.String(), "terminal probe ran") {
				t.Fatalf("terminal check did not run the child: %q", output.String())
			}
			p.Drain()
			p.AssertFocus("draft")
			p.Paste("After resume")
			p.Press("Enter")
			p.AssertContains("Latest: After resume")
		})
	}
}

func TestHarborProbeChild(t *testing.T) {
	t.Log("terminal probe ran")
	if os.Getenv("HARBOR_TEST_PROBE") == "fail" {
		t.Fatal("fixture exit failure")
	}
}
