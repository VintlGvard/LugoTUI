package core

import "testing"

func TestTextRangeAndSelectionState(t *testing.T) {
	lines := [][]string{
		{"П", "р", "и", "в", "е", "т"},
		{"🌍", " ", "Z", "W", "J", "👨‍👩‍👧"},
		{"e", "n", "d"},
	}

	r := TextRange{
		Anchor: TextPos{Line: 1, Col: 6},
		Focus:  TextPos{Line: 0, Col: 2},
	}
	start, end := r.Normalized()
	if start != (TextPos{Line: 0, Col: 2}) || end != (TextPos{Line: 1, Col: 6}) {
		t.Fatalf("unexpected normalized range: %+v..%+v", start, end)
	}
	if !r.Contains(TextPos{Line: 0, Col: 2}) || r.Contains(TextPos{Line: 1, Col: 6}) || r.Contains(TextPos{Line: 0, Col: 1}) {
		t.Fatalf("unexpected Contains semantics for %+v", r)
	}
	got := r.Extract(lines)
	want := "ивет\n🌍 ZWJ👨‍👩‍👧"
	if got != want {
		t.Fatalf("Extract = %q, want %q", got, want)
	}

	oob := TextRange{
		Anchor: TextPos{Line: -4, Col: -1},
		Focus:  TextPos{Line: 99, Col: 99},
	}
	clamped := oob.Clamp([]int{6, 6, 3})
	if clamped.Anchor != (TextPos{Line: 0, Col: 0}) || clamped.Focus != (TextPos{Line: 2, Col: 3}) {
		t.Fatalf("Clamp = %+v", clamped)
	}

	var empty TextRange
	if !empty.Empty() || empty.Extract(lines) != "" || empty.Contains(TextPos{}) {
		t.Fatalf("empty range mismatch: %+v", empty)
	}

	sel := SelectionState{
		NodeID:   "msg",
		Revision: 7,
		Range:    r,
		Active:   true,
	}
	if sel.Empty() || !sel.ValidFor("msg", 7) || sel.ValidFor("msg", 8) || sel.ValidFor("other", 7) {
		t.Fatalf("unexpected SelectionState validity: %+v", sel)
	}
	sel.Clear()
	if !sel.Empty() || sel.Active || sel.ValidFor("msg", 7) {
		t.Fatalf("expected cleared SelectionState, got %+v", sel)
	}
}
