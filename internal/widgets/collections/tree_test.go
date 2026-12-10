package collections

import (
	"fmt"
	"slices"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestTreeProjectionReusesTopologyAndRetainsChoice(t *testing.T) {
	n := widgets.Tree().SetID("tree").Filterable(true).Source("nodes")
	child := map[string]any{"id": "leaf", "text": "Київ界"}
	root := map[string]any{"id": "root", "text": "Root", "children": []any{child}}
	sibling := map[string]any{"id": "sibling", "text": "Sibling"}
	ctx := &widgets.Context{Data: map[string]any{"nodes": []any{root, sibling}}}
	s, c := State(ctx, n)
	p := treeItems(ctx, n, c)
	p.choose(s, c, 1)
	ctx.Revision++
	clone := state.CloneCollectionState(c)
	if treeItems(ctx, n, clone) != p {
		t.Fatal("unrelated transaction discarded the projection")
	}
	clone.Query = "КИЇВ"
	q := treeItems(ctx, n, clone)
	if q.data != p.data || !slices.Equal(treeIDs(q), []string{"root", "leaf"}) || !q.filterOpen(0) || len(c.Expanded) != 0 {
		t.Fatal("filter rebuilt topology, lost ancestors or affected expansion")
	}
	clone.Query = ""
	clone.SetExpanded("root", true)
	q = treeItems(ctx, n, clone)
	if q.data != p.data || !slices.Equal(treeIDs(q), []string{"root", "leaf", "sibling"}) || len(c.Expanded) != 0 {
		t.Fatal("opening the draft branch changed live expansion or lost children")
	}
	ctx.Data["nodes"] = []any{sibling, root}
	q = treeItems(ctx, n, clone)
	q.restore(s, clone)
	if q.data == p.data || !slices.Equal(treeIDs(q), []string{"sibling", "root", "leaf"}) || s.Selected != 0 {
		t.Fatal("source replacement lost stable choice or expansion")
	}
	ctx.Data["nodes"] = []any{root, child}
	q = treeItems(ctx, n, clone)
	if !q.data.invalid || len(q.items) != 0 {
		t.Fatal("ambiguous source IDs must not activate")
	}
}

func treeIDs(p *treeProjection) []string {
	ids := make([]string, len(p.items))
	for i, it := range p.items {
		ids[i] = it.ID
	}
	return ids
}

func TestTreeRichItemValidation(t *testing.T) {
	leaf := core.TreeItemSpec{ID: "child", Text: "Київ", Icon: "👩‍👩‍👧‍👦"}
	n := widgets.RichTree(core.TreeItemSpec{ID: "root", Text: "Root", Expanded: true, Children: []core.TreeItemSpec{leaf}}).ShowIcons(true)
	if err := Validate(widgets.CloneNode(n)); err != nil {
		t.Fatal(err)
	}
	for _, update := range []map[string]any{
		{"icon": "invalid\nicon"}, {"lazy": "yes"}, {"children": map[string]any{"id": "not-an-array"}},
	} {
		item := map[string]any{"id": "a", "text": "A"}
		for k, v := range update {
			item[k] = v
		}
		if err := Validate(widgets.Tree().Prop("items", []any{item})); err == nil {
			t.Errorf("accepted an invalid node: %v", item)
		}
	}
}

func BenchmarkTreeProjection(b *testing.B) {
	roots := make([]any, 512)
	for i := range roots {
		children := make([]any, 3)
		for j, name := range []string{"Київ", "界", "élan"} {
			children[j] = map[string]any{"id": fmt.Sprintf("%d-%d", i, j), "text": name}
		}
		roots[i] = map[string]any{"id": fmt.Sprint(i), "text": "Branch", "expanded": true, "children": children}
	}
	n := widgets.Tree().SetID("tree").Filterable(true).Source("nodes")
	ctx := &widgets.Context{Data: map[string]any{"nodes": roots}}
	for _, mode := range []string{"retained", "query-change", "expand-collapse"} {
		b.Run(mode, func(b *testing.B) {
			c := &state.CollectionState{}
			_ = Items(ctx, n, c)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ctx.Revision++
				switch mode {
				case "query-change":
					c.Query = []string{"КИЇВ", "界"}[i%2]
				case "expand-collapse":
					c.SetExpanded("20", i%2 != 0)
				}
				_ = Items(ctx, n, c)
			}
		})
	}
}
