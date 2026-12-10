package tuitest

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotEditorWordWrapUsesOneGeometry(t *testing.T) {
	for name, view := range map[string]Option{
		"Go":  WithView(tui.Column(tui.Textarea("draft").SetID("edit").WrapMode("word").AutoHeight(true).MinHeight(2).MaxHeight(4), tui.Text("tail").SetID("tail"))),
		"Lua": WithSource(`return {view=ui.column{ui.textarea{id="edit",bind="draft",wrap="word",auto_height=true,min_height=2,max_height=4},ui.text{id="tail",text="tail"}}}`),
	} {
		t.Run(name, func(t *testing.T) {
			p := New(t, WithSize(6, 8), WithState("draft", "абв 界é\n123456789"), view)
			assertLayoutBounds(t, p, "edit", tui.Rect{W: 6, H: 4})
			if got := strings.TrimSpace(p.Line(0)); got != "абв" {
				t.Fatalf("first word was not kept intact: %q", got)
			}
			if got := strings.TrimSpace(p.Line(1)); got != "界é" {
				t.Fatalf("wrapped wide/combining word: %q", got)
			}
			p.ClickAt(2, 1)
			p.Type("!")
			if got := strings.TrimSpace(p.Line(1)); got != "界!é" {
				t.Fatalf("click did not use the visual row: %q", got)
			}
			p.Resize(12, 8)
			assertLayoutBounds(t, p, "tail", tui.Rect{Y: 2, W: 12, H: 1})
			p.AssertContains("абв 界!é")
			p.Resize(1, 8)
			assertLayoutBounds(t, p, "edit", tui.Rect{W: 1, H: 4})
			if strings.Contains(p.Text(), "界") {
				t.Fatal("wide grapheme was partially painted in one cell")
			}
			p.Resize(6, 8)
			p.AssertFocus("edit")
			for x, want := range map[int]string{0: "界", 2: "!", 3: "é"} {
				cell, ok := p.Cell(x, 1)
				if !ok || string(cell.Rune)+cell.CombText != want {
					t.Fatalf("cell (%d,1) after resize: %+v, want %q", x, cell, want)
				}
			}
		})
	}
}

func TestPilotInputOptInWrapDoesNotInsertNewlines(t *testing.T) {
	p := New(t, WithSize(5, 6), WithView(tui.Column(
		tui.Input("draft").SetID("edit").WrapMode("word").Height(2),
		tui.Input("").SetID("legacy").Text("abc de"),
	)), WithState("draft", "abc de"))
	if got := strings.TrimSpace(p.Line(1)); got != "de" {
		t.Fatalf("wrapped Input continuation: %q", got)
	}
	p.Press("Down")
	p.Type("!")
	if got := strings.TrimSpace(p.Line(1)); got != "!de" {
		t.Fatalf("Down did not reach the continuation: %q", got)
	}
	if got := p.Line(3); strings.TrimSpace(got) != "" {
		t.Fatalf("legacy Input unexpectedly wrapped: %q", got)
	}
}
