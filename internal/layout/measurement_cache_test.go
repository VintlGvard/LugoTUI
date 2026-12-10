package layout

import (
	"fmt"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestMeasureCacheEvictsLeastRecentlyUsedWithinBothBudgets(t *testing.T) {
	for _, limits := range []struct{ entries, bytes int }{{2, 4 * measureEntryBytes}, {4, 2 * measureEntryBytes}} {
		cache := newMeasureCache(limits.entries, limits.bytes)
		one, two, three := measureKey{shape: 1}, measureKey{shape: 2}, measureKey{shape: 3}
		cache.store(one, measuredSize{width: 3, height: 5})
		cache.store(two, measuredSize{height: 8})
		if size, ok := cache.load(one); !ok || size != (measuredSize{width: 3, height: 5}) {
			t.Fatalf("warm result = %+v, %t", size, ok)
		}
		cache.store(three, measuredSize{width: 13})
		if _, ok := cache.load(two); ok {
			t.Fatal("least recently used entry survived")
		}
		if stats := cache.Stats(); stats.Entries != 2 || stats.Bytes != 2*measureEntryBytes || stats.Evictions != 1 || stats.Hits != 1 || stats.Misses != 1 {
			t.Fatalf("cache stats after eviction = %+v", stats)
		}
		for shape := uint64(4); shape < 200; shape++ {
			cache.store(measureKey{shape: shape}, measuredSize{width: 21})
			if stats := cache.Stats(); stats.Entries > limits.entries || stats.Bytes > limits.bytes {
				t.Fatalf("cache outgrew limits after %d keys: %+v", shape, stats)
			}
		}
	}
}

func TestMeasureCacheDependencyDigestsIncludeOrderAndTypedStyles(t *testing.T) {
	a := widgets.Text("first").Prop("style", core.NewStyle().FG("red"))
	b := widgets.Text("second")
	root := widgets.Column(a, b)
	prepareMeasurement(root)
	first := root.Cache.LayoutDigest
	a.Cache.InvalidateLayoutDigest()
	root.Cache.InvalidateLayoutDigest()
	a.Props["style"] = core.NewStyle().FG("blue")
	prepareMeasurement(root)
	styled := root.Cache.LayoutDigest
	root.Cache.InvalidateLayoutDigest()
	root.Children[0], root.Children[1] = root.Children[1], root.Children[0]
	prepareMeasurement(root)
	if first == 0 || styled == 0 || first == styled || root.Cache.LayoutDigest == styled {
		t.Fatalf("digest ignored style or order: %x -> %x -> %x", first, styled, root.Cache.LayoutDigest)
	}
}

func BenchmarkLayoutMeasureCache(b *testing.B) {
	for _, mode := range []string{"uncached", "lru"} {
		b.Run(mode, func(b *testing.B) {
			children := make([]*widgets.Node, 128)
			for i := range children {
				children[i] = widgets.Grid(
					widgets.Text(fmt.Sprintf("%d: overflowing content with words and 字 that wrap", i)).Wrap(true),
					widgets.Row(widgets.Button("first"), widgets.Button("second")).FlexWrap(true),
				).GridColumns("1fr", "50%")
			}
			root := widgets.Scroll(children...).Prop("show_scrollbar", "auto")
			var cache *MeasureCache
			if mode == "lru" {
				cache = NewMeasureCache()
			}
			for _, width := range []int{30, 60} {
				if err := PlaceFrame(root, nil, width, 20, false, cache); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := PlaceFrame(root, nil, 30+30*(i%2), 20, false, cache); err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
			if cache != nil {
				stats := cache.Stats()
				b.ReportMetric(float64(stats.Entries), "entries")
				b.ReportMetric(float64(stats.Bytes), "cache-bytes")
			}
		})
	}
}
