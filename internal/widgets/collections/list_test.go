package collections

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestListFilterCacheTracksSourceAndQuery(t *testing.T) {
	n := widgets.List().SetID("list").Source("items").Filterable(true)
	ctx := widgets.Context{Data: map[string]any{"items": []any{"Бета", "бонус"}}, Revision: 1}
	c := &state.CollectionState{Query: "Б"}
	first := Items(&ctx, n, c)
	if len(first) != 2 {
		t.Fatalf("matches = %+v", first)
	}
	ctx.Revision++
	ctx.Data["unrelated"] = true
	c = state.CloneCollectionState(c)
	if next := Items(&ctx, n, c); &first[0] != &next[0] {
		t.Fatal("unrelated transaction invalidated the projection")
	}
	ctx.Data["items"] = []any{"Банан", "поле"}
	if changed := Items(&ctx, n, c); len(changed) != 1 || changed[0].Text != "Банан" {
		t.Fatalf("new source did not invalidate the projection: %+v", changed)
	}
	c.Query = "л"
	if changed := Items(&ctx, n, c); len(changed) != 1 || changed[0].Text != "поле" {
		t.Fatalf("new query did not invalidate the projection: %+v", changed)
	}
}

func BenchmarkRichListFilter(b *testing.B) {
	rows := make([]any, 2000)
	for i := range rows {
		rows[i] = map[string]any{"text": "Київ élan 界", "description": "capital", "group": "Cities", "search_terms": []any{"Європа"}, "boost": float64(i % 8)}
	}
	n := widgets.List().SetID("list").Source("items").AlwaysFilter(true)
	ctx := widgets.Context{Data: map[string]any{"items": rows}}
	for _, tc := range []string{"retained", "query-change"} {
		b.Run(tc, func(b *testing.B) {
			c := &state.CollectionState{Query: "є"}
			_ = Items(&ctx, n, c)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ctx.Revision++
				if tc == "query-change" {
					c.Query = []string{"євр", "є"}[i%2]
				}
				_ = Items(&ctx, n, c)
			}
		})
	}
}
