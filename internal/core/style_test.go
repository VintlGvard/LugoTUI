package core

import "testing"

func TestStyleInheritanceResetAndComparison(t *testing.T) {
	base := NewStyle().
		FG("#aabbcc").
		BG("#112233").
		Bold(true).
		Italic(true).
		UnderlineStyle(UnderlineCurly).
		UnderlineColor("#ff0000").
		URL("https://example.com")

	if base.IsZero() || base.IsReset() {
		t.Fatalf("unexpected IsZero/IsReset on non-empty style: zero=%v reset=%v", base.IsZero(), base.IsReset())
	}

	child := NewStyle().
		Bold(false).
		Dim(true).
		Underline(false).
		StrikeThrough(true).
		Reverse(true)

	merged := child.Merge(base)

	if fg, ok := merged.Foreground(); !ok || fg != "#aabbcc" {
		t.Fatalf("Foreground = (%q, %v), want (#aabbcc, true)", fg, ok)
	}
	if bg, ok := merged.Background(); !ok || bg != "#112233" {
		t.Fatalf("Background = (%q, %v), want (#112233, true)", bg, ok)
	}
	if bold, ok := merged.IsBold(); !ok || bold {
		t.Fatalf("IsBold = (%v, %v), want (false, true)", bold, ok)
	}
	if dim, ok := merged.IsDim(); !ok || !dim {
		t.Fatalf("IsDim = (%v, %v), want (true, true)", dim, ok)
	}
	if italic, ok := merged.IsItalic(); !ok || !italic {
		t.Fatalf("IsItalic = (%v, %v), want (true, true)", italic, ok)
	}
	if ul, ok := merged.IsUnderline(); !ok || ul {
		t.Fatalf("IsUnderline = (%v, %v), want (false, true)", ul, ok)
	}
	if us, ok := merged.GetUnderlineStyle(); !ok || us != UnderlineNone {
		t.Fatalf("GetUnderlineStyle = (%q, %v), want (none, true)", us, ok)
	}
	if st, ok := merged.IsStrikeThrough(); !ok || !st {
		t.Fatalf("IsStrikeThrough = (%v, %v), want (true, true)", st, ok)
	}
	if rev, ok := merged.IsReverse(); !ok || !rev {
		t.Fatalf("IsReverse = (%v, %v), want (true, true)", rev, ok)
	}
	if u, ok := merged.GetURL(); !ok || u != "https://example.com" {
		t.Fatalf("GetURL = (%q, %v), want (https://example.com, true)", u, ok)
	}

	resetOverlay := NewStyle().Reset().FG("#ffffff")
	afterReset := resetOverlay.Merge(base)
	if !afterReset.IsReset() {
		t.Fatal("expected IsReset on merged reset style")
	}
	if fg, ok := afterReset.Foreground(); !ok || fg != "#ffffff" {
		t.Fatalf("afterReset Foreground = (%q, %v), want (#ffffff, true)", fg, ok)
	}
	if _, ok := afterReset.Background(); ok {
		t.Fatal("expected Background unset after Reset()")
	}
	if _, ok := afterReset.IsItalic(); ok {
		t.Fatal("expected Italic unset after Reset()")
	}

	cleared := NewStyle().ResetFG().ResetBG().ResetUnderlineColor().ResetURL().Merge(base)
	if fg, ok := cleared.Foreground(); !ok || fg != "" {
		t.Fatalf("ResetFG should explicitly clear inherited fg, got (%q, %v)", fg, ok)
	}
	if bg, ok := cleared.Background(); !ok || bg != "" {
		t.Fatalf("ResetBG should explicitly clear inherited bg, got (%q, %v)", bg, ok)
	}
	if uc, ok := cleared.GetUnderlineColor(); !ok || uc != "" {
		t.Fatalf("ResetUnderlineColor should clear inherited underline_color, got (%q, %v)", uc, ok)
	}
	if u, ok := cleared.GetURL(); !ok || u != "" {
		t.Fatalf("ResetURL should clear inherited url, got (%q, %v)", u, ok)
	}

	if base != NewStyle().FG("#aabbcc").BG("#112233").Bold(true).Italic(true).UnderlineStyle(UnderlineCurly).UnderlineColor("#ff0000").URL("https://example.com") {
		t.Fatal("equal Styles should compare equal")
	}
}

func TestStyleValidationAndPropsMerge(t *testing.T) {
	props := map[string]any{
		"style": map[string]any{
			"fg":              "green",
			"bold":            true,
			"underline_style": "double",
		},
		"bold":   false,
		"italic": true,
		"url":    "https://lugotui.dev",
	}
	s := StyleFromProps(props)
	if fg, ok := s.Foreground(); !ok || fg != "green" {
		t.Fatalf("Foreground = (%q, %v), want (green, true)", fg, ok)
	}
	if bold, ok := s.IsBold(); !ok || bold {
		t.Fatalf("direct prop bold=false must override style map, got (%v, %v)", bold, ok)
	}
	if italic, ok := s.IsItalic(); !ok || !italic {
		t.Fatalf("Italic = (%v, %v), want (true, true)", italic, ok)
	}
	if us, ok := s.GetUnderlineStyle(); !ok || us != UnderlineDouble {
		t.Fatalf("GetUnderlineStyle = (%q, %v), want (double, true)", us, ok)
	}

	badProps := []map[string]any{
		{"underline_style": "wavy"},
		{"url": "https://example.com/\x1b[31m"},
		{"dim": "yes"},
		{"style": map[string]any{"unknown": 1}},
		{"spans": []any{map[string]any{"text": "x", "underline_style": "bad"}}},
		{"spans": []any{map[string]any{"text": "x", "url": "bad\nurl"}}},
		{"spans": []any{map[string]any{"text": "x", "italic": "nope"}}},
	}
	for i, p := range badProps {
		n := &Node{Type: "text", ID: "t", Props: p}
		if _, err := ValidateTree(n); err == nil {
			t.Fatalf("case %d: expected validation error for %v", i, p)
		}
	}

	goodNode := &Node{
		Type: "text",
		ID:   "good",
		Props: map[string]any{
			"style":           NewStyle().FG("cyan").Dim(true),
			"italic":          true,
			"underline_style": UnderlineCurly,
			"underline_color": "red",
			"strikethrough":   true,
			"reverse":         true,
			"url":             "https://example.com",
			"spans": []any{
				map[string]any{
					"text":            "styled",
					"style":           NewStyle().BG("navy"),
					"dim":             true,
					"italic":          true,
					"underline":       true,
					"underline_style": "dotted",
					"underline_color": "yellow",
					"strikethrough":   true,
					"reverse":         true,
					"url":             "https://example.com/span",
				},
			},
		},
	}
	if _, err := ValidateTree(goodNode); err != nil {
		t.Fatalf("expected valid styled node, got: %v", err)
	}
	if cloned, err := CloneValue(NewStyle().FG("red").Bold(true)); err != nil {
		t.Fatalf("CloneValue(Style) failed: %v", err)
	} else if cs, ok := cloned.(Style); !ok || cs != NewStyle().FG("red").Bold(true) {
		t.Fatalf("unexpected cloned style: %#v", cloned)
	}
}

func TestStyleFromMapUnderlinePrecedenceDeterministic(t *testing.T) {
	for i := 0; i < 64; i++ {
		stCurly, err := StyleFromMap(map[string]any{
			"underline":       false,
			"underline_style": "curly",
		})
		if err != nil {
			t.Fatalf("iteration %d curly failed: %v", i, err)
		}
		if us, ok := stCurly.GetUnderlineStyle(); !ok || us != UnderlineCurly {
			t.Fatalf("iteration %d: expected underline_style=%q ok=true, got %q ok=%v", i, UnderlineCurly, us, ok)
		}
		if u, ok := stCurly.IsUnderline(); !ok || !u {
			t.Fatalf("iteration %d: expected underline=true ok=true, got %v ok=%v", i, u, ok)
		}

		stNone, err := StyleFromMap(map[string]any{
			"underline":       true,
			"underline_style": "none",
		})
		if err != nil {
			t.Fatalf("iteration %d none failed: %v", i, err)
		}
		if us, ok := stNone.GetUnderlineStyle(); !ok || us != UnderlineNone {
			t.Fatalf("iteration %d: expected underline_style=%q ok=true, got %q ok=%v", i, UnderlineNone, us, ok)
		}
		if u, ok := stNone.IsUnderline(); !ok || u {
			t.Fatalf("iteration %d: expected underline=false ok=true, got %v ok=%v", i, u, ok)
		}
	}
}
