package runtime

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestDevTelemetryOnlyRecordsCommittedHostEvents(t *testing.T) {
	r := &Runtime{}
	r.EnableDevTools(terminal.ParseKeySpec("F12"), nil)
	r.GoActions = map[string]func(*Runtime, map[string]any) error{
		"private-action": func(rt *Runtime, event map[string]any) error {
			rt.Emit("private-host-event", "private-payload")
			if event["fail"] == true {
				return errors.New("private-error")
			}
			return nil
		},
	}
	if r.devCapture() != nil {
		t.Fatal("closed local inspector allocated telemetry")
	}
	r.devTools.show()
	if err := r.Action("private-action", map[string]any{"fail": true}); err == nil {
		t.Fatal("failed action committed")
	}
	if err := r.Action("private-action", nil); err != nil {
		t.Fatal(err)
	}
	got := r.devCapture().recent()
	if len(got) != 3 || got[0].Kind != "command" || got[0].Status != "error" || got[1].Kind != "host" || got[2].Kind != "command" {
		t.Fatalf("unexpected committed event metadata: %+v", got)
	}
	if strings.Contains(fmt.Sprint(got), "private-") {
		t.Fatal("raw diagnostic event data escaped")
	}
	for range devEventLimit * 2 {
		r.Emit("more events", nil)
	}
	got = r.devCapture().recent()
	if len(got) != devEventLimit || got[0].Sequence+devEventLimit-1 != got[devEventLimit-1].Sequence {
		t.Fatalf("event ring is unbounded or out of order: %+v", got)
	}
	r.devTools.key(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
	if r.devCapture() != nil {
		t.Fatal("closed local inspector retained telemetry")
	}
}

func TestDevModelRedactsMaskedAndUnknownFields(t *testing.T) {
	r := &Runtime{Data: map[string]any{
		"private": "omitted-value", "hidden": "bound-value",
		"stats": map[string]any{"count": 12, "label": "hello\x1b]0;stripped-value\x07", "private": "nested-value"},
	}}
	input := &widgets.Node{Type: "input", ID: "key", Props: map[string]any{"echo": "password", "bind": "hidden", "hidden": true}}
	r.Nodes = map[string]*widgets.Node{"key": input}
	r.EnableDevTools(terminal.ParseKeySpec("F12"), [][]string{{"hidden"}, {"stats", "count"}, {"stats", "label"}, {"stats"}})
	delete(r.Nodes, "key")
	got := strings.Join(r.devModelLines(), "\n")
	if strings.Contains(got, "-value") || !strings.Contains(got, "hidden: [redacted]") || !strings.Contains(got, "stats.count: 12") || !strings.Contains(got, `stats.label: "hello"`) {
		t.Fatalf("unexpected safe model projection: %s", got)
	}
	if !strings.Contains(got, "stats: [redacted]") {
		t.Fatal("container values must not be dumped")
	}
}

func TestDevToolsFrameSamples(t *testing.T) {
	r := &Runtime{Root: &widgets.Node{Type: "text", Props: map[string]any{"text": "marker"}}}
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	s.SetSize(80, 24)
	r.EnableDevTools(terminal.ParseKeySpec("F12"), nil)
	r.Draw(s, "")
	r.devTools.show()
	r.Draw(s, "")
	got := r.devCapture().frame
	if got.Sequence != 1 || got.DirtyCells <= 0 || got.NodeCount != 1 {
		t.Fatalf("first inspector frame: %+v", got)
	}
	r.Draw(s, "")
	if got = r.devCapture().frame; got.Sequence != 2 || got.DirtyCells != 0 {
		t.Fatalf("static tree must produce a clean diff: %+v", got)
	}
}

func BenchmarkDevToolsFrame(b *testing.B) {
	for _, mode := range []string{"off", "closed", "ipc", "tree", "runtime", "events-full"} {
		b.Run(mode, func(b *testing.B) {
			r := &Runtime{Root: &widgets.Node{Type: "column", Props: map[string]any{}}}
			for range 96 {
				r.Root.Children = append(r.Root.Children, &widgets.Node{Type: "text", Props: map[string]any{"text": "frame row"}})
			}
			r.treeIndex = indexCommittedTree(r.Root, 0)
			s := tcell.NewSimulationScreen("UTF-8")
			if err := s.Init(); err != nil {
				b.Fatal(err)
			}
			b.Cleanup(s.Fini)
			s.SetSize(80, 24)
			if mode == "ipc" {
				r.EnableIPCDebug()
			} else if mode != "off" {
				r.EnableDevTools(terminal.ParseKeySpec("F12"), nil)
			}
			if mode == "tree" || mode == "runtime" || mode == "events-full" {
				r.devTools.show()
			}
			if mode == "runtime" {
				r.devTools.page = devRuntimePage
			}
			if mode == "events-full" {
				r.devTools.page = devEventsPage
				for range devEventLimit {
					r.devCapture().recordHost("fixture")
				}
			}
			r.Draw(s, "")
			b.ReportAllocs()
			for b.Loop() {
				r.Draw(s, "")
			}
		})
	}
}

func TestDevUnknownCommandOriginIsNotFormatted(t *testing.T) {
	r := &Runtime{}
	r.EnableDevTools(terminal.ParseKeySpec("F12"), nil)
	r.devTools.show()
	if err := r.DispatchCommand(core.Command{ID: "unregistered", Origin: "private-origin"}); err == nil {
		t.Fatal("unknown action unexpectedly accepted")
	}
	got := r.devCapture().recent()
	if len(got) != 1 || got[0].Source != "other" {
		t.Fatalf("unknown origin was not redacted: %+v", got)
	}
}
