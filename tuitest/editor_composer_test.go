package tuitest

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotComposerSubmitAndNewlines(t *testing.T) {
	for name, view := range map[string]Option{
		"Go":  WithView(tui.Column(tui.Textarea("draft").SetID("edit").SubmitOnEnter(true).OnSubmit("submit").AutoHeight(true).MinHeight(2).MaxHeight(3))),
		"Lua": WithSource(`return {view=ui.column{ui.textarea{id="edit",bind="draft",submit_on_enter=true,on_submit="submit",auto_height=true,min_height=2,max_height=3}}}`),
	} {
		t.Run(name, func(t *testing.T) {
			var submitted atomic.Value
			var submits atomic.Int32
			p := New(t, WithSize(16, 8), WithClock(tui.NewVirtualClock(time.Time{})), view, WithAction("submit", func(_ *tui.Runtime, event any) error {
				submitted.Store(event.(map[string]any)["value"])
				submits.Add(1)
				return nil
			}))
			assertLayoutBounds(t, p, "edit", tui.Rect{W: 16, H: 2})
			p.Type("a")
			p.Press("Shift+Enter")
			p.Type("б")
			p.Press("Alt+Enter")
			p.Type("界")
			p.Press("Ctrl+J")
			p.Type("é")
			p.Advance(time.Second)
			assertLayoutBounds(t, p, "edit", tui.Rect{W: 16, H: 3})
			if submits.Load() != 0 {
				t.Fatal("newline submitted the composer")
			}
			p.Press("Enter", "Ctrl+Enter")
			if got := submitted.Load(); got != "a\nб\n界\né" || submits.Load() != 2 {
				t.Fatalf("submit = %q (%d calls)", got, submits.Load())
			}
		})
	}
}

func TestPilotComposerDefersOnlyCommandsToBindings(t *testing.T) {
	var hits atomic.Int32
	root := tui.Column(tui.Column(tui.Textarea("").SetID("edit").Text("first\nsecond").SubmitOnEnter(true).
		KeyDo("Alt+Down", func() { hits.Or(1) })).KeyDo("Ctrl+W", func() { hits.Or(2) })).
		KeyDo("Alt+Up", func() { hits.Or(4) }).KeyDo("Shift+Enter F2", func() { hits.Or(8) }).KeyDo("q", func() { hits.Or(16) })
	p := New(t, WithSize(16, 6), WithView(root), WithClock(tui.NewVirtualClock(time.Time{})))
	p.Press("Alt+Down", "Ctrl+W", "Alt+Up", "Shift+Enter F2", "q")
	if got := hits.Load(); got != 15 || p.Line(0) != "qfirst" || p.Line(1) != "second" {
		t.Fatalf("hits = %b, screen = %q", got, p.Text())
	}
}

func TestPilotEditorHardLineNavigationAndWordPurges(t *testing.T) {
	var value atomic.Value
	p := New(t, WithSize(8, 9), WithView(tui.Column(tui.Textarea("").SetID("edit").Text("абвгдёжзик\nxx yy\nlast").Height(6).OnSubmitText(func(s string) { value.Store(s) }))))
	p.Press("Right Right Alt+Down")
	p.Type("!")
	if p.Line(2) != "xx! yy" {
		t.Fatalf("Alt+Down did not skip visual continuations: %q", p.Text())
	}
	p.Press("Alt+B Ctrl+Right Alt+Backspace")
	if p.Line(2) != " yy" {
		t.Fatalf("word navigation/backspace: %q", p.Text())
	}
	p.Press("Alt+F Ctrl+W Alt+Down End Ctrl+U Ctrl+Z Ctrl+Home Ctrl+K")
	p.Press("Ctrl+Enter")
	if got := value.Load(); got != "\n \nlast" {
		t.Fatalf("word and line purges across hard lines: %q", got)
	}
	p.Press("Enter", "Ctrl+Enter")
	if got := value.Load(); got != "\n\n \nlast" {
		t.Fatalf("legacy Enter did not insert a newline: %q", got)
	}
}
