package tui_test

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestStyledDocumentWrapsWholeGraphemesAcrossSpans(t *testing.T) {
	first := tui.NewStyle().FG("red").URL("https://example.com/a")
	second := tui.NewStyle().Bold(true)
	spans := []tui.StyledSpan{{Text: "e", Style: first}, {Text: "\u0301界👩", Style: second}, {Text: "\u200d💻Z\t!", Style: first}}
	doc, err := tui.NewStyledDocument(tui.StyledLine{Spans: spans, Width: 999}, tui.StyledLine{})
	if err != nil {
		t.Fatal(err)
	}
	if spans[1].Text != "\u0301界👩" {
		t.Fatal("constructor mutated its input")
	}
	spans[0].Text = "changed"
	check := func(width int, words []string, columns []int) {
		t.Helper()
		lines := tui.WrapStyledLines(doc, width)
		if len(lines) != len(words) {
			t.Fatalf("width %d: got %d lines, want %d: %+v", width, len(lines), len(words), lines)
		}
		for i, line := range lines {
			var plain strings.Builder
			for _, span := range line.Spans {
				plain.WriteString(span.Text)
			}
			if plain.String() != words[i] || line.Width != columns[i] {
				t.Fatalf("width %d, row %d: %q (%d columns), want %q (%d columns)", width, i, plain.String(), line.Width, words[i], columns[i])
			}
		}
	}
	check(3, []string{"é界", "👩‍💻Z", "  !", ""}, []int{3, 3, 3, 0})
	check(0, []string{"é界👩‍💻Z  !", ""}, []int{9, 0})
	check(1, []string{"é", "界", "👩‍💻", "Z", "  ", "!", ""}, []int{1, 2, 2, 1, 2, 1, 0})
	rows := tui.WrapStyledLines(doc, 3)
	if got := rows[0].Spans; len(got) != 2 || got[0] != (tui.StyledSpan{Text: "é", Style: first}) || got[1].Style != second {
		t.Fatalf("wrong styles across a combining mark: %+v", got)
	}
	if got := rows[1].Spans[0]; got.Text != "👩‍💻" || got.Style != second {
		t.Fatalf("wrong style across a ZWJ: %+v", got)
	}
	rows[0].Spans[0] = tui.StyledSpan{Text: "changed"}
	if doc.PlainText() != "é界👩‍💻Z\t!\n" || tui.WrapStyledLines(doc, 3)[0].Spans[0].Text != "é" {
		t.Fatal("a returned slice changed the document")
	}
}

func TestStyledDocumentValidatesLiteralSpans(t *testing.T) {
	for _, input := range []string{"a\nb", "a\rb", "\x1b[31m", "\x00", "\u009d", "\xff", strings.Repeat("x", 1<<20+1)} {
		if _, err := tui.NewStyledDocument(tui.StyledLine{Spans: []tui.StyledSpan{{Text: input}}}); err == nil {
			t.Errorf("accepted invalid styled line (length %d, prefix %q)", len(input), input[:min(10, len(input))])
		}
	}
	var doc tui.StyledDocument
	if lines := tui.WrapStyledLines(doc, 1); len(lines) != 1 || lines[0].Width != 0 || len(lines[0].Spans) != 0 {
		t.Fatalf("zero document: %+v", lines)
	}
	doc, err := tui.NewStyledDocument(tui.StyledLine{Spans: []tui.StyledSpan{{Text: "\u0301🇫🇷👍🏿"}}})
	if err != nil {
		t.Fatal(err)
	}
	if lines := tui.WrapStyledLines(doc, 1); len(lines) != 3 || lines[0].Width != 0 || lines[1].Spans[0].Text != "🇫🇷" || lines[2].Width != 2 {
		t.Fatalf("zero-width mark, flag or skin tone split: %+v", lines)
	}
}
