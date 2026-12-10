package tuitest

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func TestPilotEditorAtomicSpanEditHistory(t *testing.T) {
	for name, view := range map[string]Option{
		"Go": WithView(tui.Textarea("draft").SetID("edit").EditorSpans(
			tui.EditorSpan{Start: 1, End: 7, FG: "red", Bold: true, Italic: true, Atomic: true, Tag: "chip"},
		)),
		"Lua": WithSource(`return {view=ui.textarea{id="edit",bind="draft",editor_spans={{start=1,['end']=7,fg='red',bold=true,italic=true,atomic=true,tag='chip'}}}}`),
	} {
		t.Run(name, func(t *testing.T) {
			p := New(t, WithSize(16, 4), WithState("draft", "a界éz"), WithClock(tui.NewVirtualClock(time.Time{})), view)
			assertMarked := func(x int) {
				t.Helper()
				c, ok := p.Cell(x, 0)
				fg, _, attrs := c.Style.Decompose()
				if !ok || c.Rune != '界' || fg != tcell.ColorRed || attrs&(tcell.AttrBold|tcell.AttrItalic) != tcell.AttrBold|tcell.AttrItalic {
					t.Fatalf("span style at %d: %+v", x, c)
				}
			}
			assertMarked(1)
			p.Paste("б🙂")
			assertMarked(4)
			p.Press("Right Right")
			p.Type("!")
			if got := strings.TrimSpace(p.Line(0)); got != "б🙂a界é!z" {
				t.Fatalf("cursor landed inside atom: %q", got)
			}
			p.Press("Left Backspace")
			if got := strings.TrimSpace(p.Line(0)); got != "б🙂a!z" {
				t.Fatalf("backspace did not remove entire atom: %q", got)
			}
			p.Press("Ctrl+Z")
			assertMarked(4)
			p.Press("Ctrl+Y")
			if got := strings.TrimSpace(p.Line(0)); got != "б🙂a!z" {
				t.Fatalf("redo did not remove entire atom: %q", got)
			}
			p.Press("Ctrl+Z")
			p.Drag(4, 0, 7, 0)
			p.Type("X")
			if got := strings.TrimSpace(p.Line(0)); got != "б🙂aX!z" {
				t.Fatalf("drag selected less than the atom: %q", got)
			}
		})
	}
}
