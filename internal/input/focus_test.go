package input

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestModalScopeAndExplicitNavigation(t *testing.T) {
	outsideBtn := &widgets.Node{
		Type: "button",
		ID:   "outside",
		Clip: core.Rect{X: 0, Y: 0, W: 10, H: 1},
	}
	modalBtn1 := &widgets.Node{
		Type:  "button",
		ID:    "m1",
		Props: map[string]any{"nav_right": "m2"},
		Clip:  core.Rect{X: 2, Y: 2, W: 8, H: 1},
	}
	modalBtn2 := &widgets.Node{
		Type:  "button",
		ID:    "m2",
		Props: map[string]any{"nav": map[string]any{"left": "m1", "down": "none"}},
		Clip:  core.Rect{X: 12, Y: 2, W: 8, H: 1},
	}
	modalBtn3 := &widgets.Node{
		Type: "button",
		ID:   "m3",
		Clip: core.Rect{X: 12, Y: 5, W: 8, H: 1},
	}
	modal := &widgets.Node{
		Type:     "box",
		ID:       "dialog",
		Props:    map[string]any{"modal": true},
		Clip:     core.Rect{X: 1, Y: 1, W: 22, H: 8},
		Children: []*widgets.Node{modalBtn1, modalBtn2, modalBtn3},
	}
	root := &widgets.Node{
		Type:     "box",
		ID:       "root",
		Clip:     core.Rect{X: 0, Y: 0, W: 40, H: 20},
		Children: []*widgets.Node{outsideBtn, modal},
	}

	if got := Scope(root); got != modal {
		t.Fatalf("expected active modal scope, got %v", got)
	}
	if InScope(root, outsideBtn) {
		t.Fatal("outside button must not be in modal scope")
	}
	if !InScope(root, modalBtn1) {
		t.Fatal("modal child should be in scope")
	}

	if target, disabled := ExplicitNavTarget(modalBtn2, "down"); disabled != true || target != "" {
		t.Fatalf("expected down disabled, got target=%q disabled=%v", target, disabled)
	}
	if next := FindDirectionNode(root, modalBtn1, "right"); next != modalBtn2 {
		t.Fatalf("expected explicit right target m2, got %v", next)
	}
	if blocked := FindDirectionNode(root, modalBtn2, "down"); blocked != nil {
		t.Fatalf("expected disabled down navigation to return nil, got %v", blocked)
	}
	if spatial := FindDirectionNode(root, modalBtn1, "down"); spatial != modalBtn3 {
		t.Fatalf("expected spatial down navigation to m3, got %v", spatial)
	}
}
