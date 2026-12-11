package runtime

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestDevTreeTraversalIsBoundedAndReadOnly(t *testing.T) {
	root := &widgets.Node{Type: "column", Props: map[string]any{"hidden": true}}
	for range devTreeLimit * 2 {
		root.Children = append(root.Children, &widgets.Node{Type: "text"})
	}
	leaf := root.Children[0]
	leaf.Rect = core.Rect{W: 4, H: 7}
	before := *leaf
	count := walkDevTree(root, devTreeLimit, func(_ *widgets.Node, index, depth int, hidden bool) {
		if index >= devTreeLimit || depth > 1 || !hidden {
			t.Fatalf("index=%d depth=%d hidden=%t", index, depth, hidden)
		}
	})
	if count != devTreeLimit || leaf.Rect != before.Rect || len(root.Children) != devTreeLimit*2 {
		t.Fatalf("count=%d or input tree changed", count)
	}
}
