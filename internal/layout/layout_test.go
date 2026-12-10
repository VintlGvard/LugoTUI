package layout

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestGeometrySizePropBoundedAndCache(t *testing.T) {
	box := &widgets.Node{
		Type: "box",
		ID:   "box1",
		Props: map[string]any{
			"width":     "50%",
			"min_width": 15,
			"max_width": 40,
			"padding":   []int{1, 2},
			"border":    "rounded",
		},
	}

	pct := SizeProp(box, "width", 100, 10)
	if pct != 50 {
		t.Fatalf("expected 50%% of 100 = 50, got %v", pct)
	}
	if bounded := Bounded(box, "width", pct, 100); bounded != 40 {
		t.Fatalf("expected max_width clamp 40, got %v", bounded)
	}
	if boundedLow := Bounded(box, "width", 5, 100); boundedLow != 15 {
		t.Fatalf("expected min_width clamp 15, got %v", boundedLow)
	}
	insets := Insets(box)
	if insets.Top != 2 || insets.Right != 3 || insets.Bottom != 2 || insets.Left != 3 {
		t.Fatalf("unexpected combined border+padding insets: %+v", insets)
	}

	lbl := &widgets.Node{
		Type:  "text",
		ID:    "lbl",
		Props: map[string]any{"bind": "greeting", "text": "fallback"},
	}
	scroll := &widgets.Node{
		Type:     "scroll",
		ID:       "sc",
		Children: []*widgets.Node{box, lbl},
	}

	data := map[string]any{"greeting": "hello"}
	if !SyncLayoutText(scroll, data, nil) {
		t.Fatal("expected initial SyncLayoutText to report change")
	}
	if SyncLayoutText(scroll, data, nil) {
		t.Fatal("expected second SyncLayoutText with unchanged data to report false")
	}
	data["greeting"] = "world"
	if !SyncLayoutText(scroll, data, nil) {
		t.Fatal("expected SyncLayoutText to detect bound string update")
	}

	lbl.Cache.IntrinsicValid = true
	lbl.Cache.MeasuredValid = true
	InvalidateMeasure(scroll)
	if lbl.Cache.IntrinsicValid || lbl.Cache.MeasuredValid {
		t.Fatal("expected InvalidateMeasure to clear descendant measure cache")
	}

	states := map[string]*state.WidgetState{"sc": {Scroll: 4}}
	d1 := ScrollDigest(scroll, states)
	d2 := ScrollDigest(scroll, states)
	if d1 != d2 {
		t.Fatal("ScrollDigest must be deterministic")
	}
	states["sc"].Scroll = 5
	if d3 := ScrollDigest(scroll, states); d3 == d1 {
		t.Fatal("expected ScrollDigest change when scroll offset changes")
	}
}
