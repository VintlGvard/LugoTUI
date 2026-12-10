package runtime

import (
	"slices"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
)

func TestLimitedLinesNeverExceedsLimit(t *testing.T) {
	for _, txt := range []string{"ab", "a b", "ab cd", "👩‍💻界", "ab\ncd"} {
		for width := 1; width <= 4; width++ {
			all := text.Lines(txt, width, true)
			for limit := 0; limit <= len(all)+1; limit++ {
				got := text.LimitedLines(txt, width, true, limit)
				want := all[:min(limit, len(all))]
				if !slices.Equal(got, want) {
					t.Errorf("text %q width %d limit %d: got %q, want %q", txt, width, limit, got, want)
				}
			}
		}
	}
}

func TestTextareaSuggestionDoesNotScanText(t *testing.T) {
	n := &widgets.Node{Type: "textarea"}
	s := &state.WidgetState{Value: strings.Repeat("hello world\n", 10000)}
	allocations := testing.AllocsPerRun(10, func() {
		if got := editors.Suggestion(n, s); got != "" {
			t.Fatalf("textarea suggestion: %q", got)
		}
	})
	if allocations != 0 {
		t.Fatalf("textarea suggestions allocated %g times", allocations)
	}
}

func TestNearestPositionPrefersClosestRow(t *testing.T) {
	lines := text.WrapEditorLines(text.Graphemes("界\nx"), 200001, true, text.CharEditorWrap, nil)
	if got := lines.NearestPosition(200001, 0); got != 1 {
		t.Fatalf("cursor jumped to another row: %d", got)
	}
	if got := lines.NearestPosition(0, 1); got != 2 {
		t.Fatalf("cursor stayed on another row: %d", got)
	}
	if got := lines.NearestPosition(2, 0); got != 1 {
		t.Fatalf("nearest column: %d", got)
	}
	if got := lines.NearestPosition(1, 0); got != 0 {
		t.Fatalf("equal distances must keep first position: %d", got)
	}
}

func TestLimitedLinesLeadingAndTrailingSpacesAndPasteSanitization(t *testing.T) {
	if got := text.Lines("  hello", 6, true); !slices.Equal(got, []string{"  hell", "o"}) {
		t.Fatalf("leading spaces wrap: got %q, want [\"  hell\" \"o\"]", got)
	}
	if got := text.Lines("ab ", 2, true); !slices.Equal(got, []string{"ab"}) {
		t.Fatalf("trailing space wrap: got %q, want [\"ab\"]", got)
	}
	r, err := Load(`return {
		view = {
			type = 'column',
			id = 'root',
			{ type = 'input', id = 'in', width = 10, height = 1 },
			{ type = 'textarea', id = 'ta', width = 10, height = 4 },
		}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.SetFocus("in"); err != nil {
		t.Fatal(err)
	}
	if err := r.Paste("a\tb\x00c"); err != nil {
		t.Fatal(err)
	}
	if got := r.State["in"].Value; got != "a bc" {
		t.Fatalf("input paste sanitization: got %q, want %q", got, "a bc")
	}
	if err := r.SetFocus("ta"); err != nil {
		t.Fatal(err)
	}
	if err := r.Paste("line1\r\nline2\t\x00end"); err != nil {
		t.Fatal(err)
	}
	if got := r.State["ta"].Value; got != "line1\nline2 end" {
		t.Fatalf("textarea paste sanitization: got %q, want %q", got, "line1\nline2 end")
	}
}

func TestViewportLinesPreservesCRLF(t *testing.T) {
	n := widgets.Viewport("")
	n.Cache.LastPropText = "a\r\nb"
	lines := widgets.PrepareViewport(n, &state.WidgetState{}, 10, 2)
	if lines.Len() != 2 {
		t.Fatalf("expected 2 lines for CRLF, got %d", lines.Len())
	}
	first, _ := lines.ASCII(lines.Row(0))
	second, _ := lines.ASCII(lines.Row(1))
	if lines.Row(0).Line != 0 || lines.Row(1).Line != 1 || first != "a" || second != "b" {
		t.Fatalf("unexpected logical lines: %+v", lines)
	}
}
