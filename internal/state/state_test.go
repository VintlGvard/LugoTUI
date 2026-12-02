package state

import (
	"slices"
	"testing"
	"time"
)

func TestWidgetCollectionAndPrimitiveState(t *testing.T) {
	if CloneCollectionState(nil) != nil {
		t.Fatal("CloneCollectionState(nil) should be nil")
	}
	cs := &CollectionState{Query: "abc", Editing: true, X: 3, Expanded: map[string]bool{"root": true}}
	csCopy := CloneCollectionState(cs)
	csCopy.Expanded["root"] = false
	if !cs.Expanded["root"] {
		t.Fatal("CloneCollectionState aliased Expanded map")
	}
	cs.SetExpanded("root", true)
	if cs.ExpandedVer != 0 {
		t.Fatalf("expected no version bump for unchanged expansion, got %d", cs.ExpandedVer)
	}
	cs.SetExpanded("leaf", true)
	if cs.ExpandedVer != 1 {
		t.Fatalf("expected version bump to 1, got %d", cs.ExpandedVer)
	}

	if ClonePrimitiveState(nil) != nil {
		t.Fatal("ClonePrimitiveState(nil) should be nil")
	}
	ps := &PrimitiveState{Initialized: true, Page: 2, Elapsed: time.Second}
	psCopy := ClonePrimitiveState(ps)
	psCopy.Page = 9
	if ps.Page != 2 {
		t.Fatal("ClonePrimitiveState mutated source")
	}

	ws := &WidgetState{Value: "ab\ncd"}
	g, pos := ws.EditorIndex(2, true)
	if !slices.Equal(g, []string{"a", "b", "\n", "c", "d"}) || len(pos) != 6 || pos[3] != [2]int{0, 1} {
		t.Fatalf("EditorIndex multiline mismatch: g=%q pos=%v", g, pos)
	}
	_, posFlat := ws.EditorIndex(2, false)
	if posFlat[3] != [2]int{2, 0} || posFlat[5] != [2]int{4, 0} {
		t.Fatalf("EditorIndex single-line mismatch: pos=%v", posFlat)
	}
}

func TestCloneDataEqualValueAndNotify(t *testing.T) {
	src := map[string]any{"nested": map[string]any{"k": "v"}}
	cp := CloneData(src)
	cp["nested"].(map[string]any)["k"] = "mutated"
	if src["nested"].(map[string]any)["k"] != "v" {
		t.Fatal("CloneData aliased nested map")
	}
	if !EqualValue(nil, nil) || EqualValue("a", 1) || !EqualValue(1.5, 1.5) {
		t.Fatal("EqualValue mismatch")
	}
	var gotNew map[string]any
	Notify([]Observer{func(_ string, _, newVal any) {
		gotNew = newVal.(map[string]any)
		gotNew["x"] = 2
	}}, "nested", nil, src["nested"])
	if _, leaked := src["nested"].(map[string]any)["x"]; leaked {
		t.Fatal("Notify leaked mutable map to observer")
	}
}
