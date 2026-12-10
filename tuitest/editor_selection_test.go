package tuitest

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotTextSelectionTracksOnlyItsNode(t *testing.T) {
	clip := &fakeTestClipboard{text: "sentinel"}
	p := New(t, WithSize(16, 8), WithClipboard(clip), WithReservedKeys(tui.AppReservedKeys()),
		WithClock(tui.NewVirtualClock(time.Unix(1, 0))), WithState("body", "a界éyz first more"),
		WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			return tui.Column(tui.Text("").Bind("body").SetID("doc").Selectable(true).Height(3),
				tui.Text(rt.String("status", "old"))).Key("F1", "status").Key("F2", "body")
		}), WithHandlers(map[string]tui.ActionHandler{
			"status": func(rt *tui.Runtime, _ any) error { return rt.Set("status", "new") },
			"body":   func(rt *tui.Runtime, _ any) error { return rt.Set("body", "a界éyz other more") },
		}))
	unselected, _ := p.Cell(3, 0)
	p.Drag(0, 0, 5, 0)
	before := p.Selection()
	if before.Empty() {
		t.Fatal("expected mouse selection")
	}
	selected, _ := p.Cell(3, 0)
	if selected.Style == unselected.Style {
		t.Fatal("expected selected cell style")
	}
	p.Press("F1")
	p.AssertContains("new")
	if got := p.Selection(); got.Empty() || got.NodeID != before.NodeID || got.Range != before.Range {
		t.Fatalf("unrelated update changed selection: before=%+v after=%+v", before, got)
	}
	if cell, _ := p.Cell(3, 0); cell.Style != selected.Style {
		t.Fatalf("retained selection not painted: %+v", cell)
	}
	p.Press("Ctrl+C")
	if got, err := clip.Read(); err != nil || got != "a界éy" {
		t.Fatalf("retained selection clipboard: %q, %v", got, err)
	}
	p.Press("F2")
	if p.Selection().Active {
		t.Fatal("bound content change did not clear selection")
	}
	p.Drag(0, 0, 5, 0)
	if p.Selection().Empty() {
		t.Fatal("expected selection after new drag")
	}
	p.Resize(7, 8)
	if p.Selection().Active {
		t.Fatal("visual coordinates survived editor-independent Text reflow")
	}
}
