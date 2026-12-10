package runtime

import (
	"bytes"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func mustPlace(t testing.TB, r *Runtime, w, h int) {
	t.Helper()
	if err := r.Layout(w, h); err != nil {
		t.Fatal(err)
	}
}

func TestMeasureCacheSharesUnchangedReactiveMeasurementsAndResizeRoundTrip(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Column(widgets.Text("").Bind("label").Wrap(true).SetID("text"), widgets.Text("unchanged"))
	}, map[string]any{"label": "a b c d e f g h i j k l m n o p"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	mustPlace(t, r, 20, 10)
	root, wide := r.Root, r.Nodes["text"].Rect
	initial := r.measureCache.Stats()
	if err := r.Set("unrelated", true); err != nil {
		t.Fatal(err)
	}
	mustPlace(t, r, 20, 10)
	if after := r.measureCache.Stats(); root == r.Root || after.Hits <= initial.Hits || after.Misses != initial.Misses {
		t.Fatalf("unrelated Set did not reuse measurements: %+v -> %+v", initial, after)
	}
	mustPlace(t, r, 8, 10)
	narrow := r.measureCache.Stats()
	if r.Nodes["text"].Rect.H <= wide.H || narrow.Misses <= initial.Misses {
		t.Fatalf("new width reused stale height: rect=%+v cache=%+v", r.Nodes["text"].Rect, narrow)
	}
	mustPlace(t, r, 20, 10)
	if after := r.measureCache.Stats(); r.Nodes["text"].Rect != wide || after.Hits <= narrow.Hits || after.Misses != narrow.Misses {
		t.Fatalf("resize round-trip did not reuse widths: rect=%+v cache=%+v", r.Nodes["text"].Rect, after)
	}
}

func TestMeasureCacheInvalidatesBoundMemoTextWithoutRebuilding(t *testing.T) {
	builds := 0
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Column(rt.Memo("text", func() *widgets.Node {
			builds++
			return widgets.Column(widgets.Text("").Bind("label").Wrap(true).SetID("text")).SetID("memo")
		}))
	}, map[string]any{"label": "short"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	mustPlace(t, r, 10, 16)
	node, initial := r.Nodes["memo"], r.measureCache.Stats()
	beforeHeight := node.Rect.H
	if err := r.Set("label", strings.Repeat("long text ", 5)); err != nil {
		t.Fatal(err)
	}
	mustPlace(t, r, 10, 16)
	if builds != 1 || r.Nodes["memo"] != node || node.Rect.H <= beforeHeight || r.measureCache.Stats().Misses <= initial.Misses {
		t.Fatalf("bound change: builds=%d, rect=%+v, cache=%+v", builds, node.Rect, r.measureCache.Stats())
	}
}

func TestMeasureCacheInvalidatesCopiedPathsAndReusesTheirNeighbors(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Column(widgets.Text("short").Wrap(true).SetID("text"), widgets.Text("tag")).SetID("branch"),
		widgets.Text("neighbor").SetID("neighbor"),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	mustPlace(t, r, 12, 20)
	neighbor, branch := r.Nodes["neighbor"], r.Nodes["branch"]
	neighborDigest, branchDigest := neighbor.Cache.LayoutDigest, branch.Cache.LayoutDigest
	stats, height := r.measureCache.Stats(), branch.Rect.H
	patch := func(props map[string]any) int {
		t.Helper()
		if err := r.Patch("text", props); err != nil {
			t.Fatal(err)
		}
		if r.Nodes["branch"] == branch || r.Nodes["branch"].Cache.LayoutDigest != 0 || r.Nodes["neighbor"] != neighbor {
			t.Fatal("CoW did not invalidate exactly the copied path")
		}
		mustPlace(t, r, 12, 20)
		next := r.measureCache.Stats()
		branch = r.Nodes["branch"]
		if neighbor.Cache.LayoutDigest == 0 || neighbor.Cache.LayoutDigest != neighborDigest || branch.Cache.LayoutDigest == branchDigest ||
			next.Hits <= stats.Hits || next.Misses <= stats.Misses {
			t.Fatalf("CoW measurements: %+v -> %+v", stats, next)
		}
		stats, branchDigest = next, branch.Cache.LayoutDigest
		return branch.Rect.H
	}
	wrapped := patch(map[string]any{"text": "the quick brown fox jumps over the lazy dog"})
	if wrapped <= height {
		t.Fatalf("text measurement did not reach parent: %d -> %d", height, wrapped)
	}
	padded := patch(map[string]any{"padding": core.Sides{Left: 2, Right: 2, Top: 1, Bottom: 1}})
	if padded <= wrapped {
		t.Fatalf("padding did not change height: %d -> %d", wrapped, padded)
	}
	if unwrapped := patch(map[string]any{"wrap": "none"}); unwrapped >= padded {
		t.Fatalf("wrap toggle did not change height: %d -> %d", padded, unwrapped)
	}
}

func TestMeasureCacheMatchesUncachedLayoutThroughCoW(t *testing.T) {
	makeTree := func() *widgets.Node {
		return widgets.Column(
			widgets.Scroll(widgets.Grid(
				widgets.Text("the quick brown fox jumps").Wrap(true).SetID("text"),
				widgets.Text("tag").SetID("tag"),
				widgets.Row(widgets.Button("focus").SetID("target"), widgets.Text("next")).FlexWrap(true),
			).GridColumns("1fr", "auto").GridRows("auto", "auto")).Height(5).Prop("show_scrollbar", "auto").SetID("scroll"),
			widgets.Text("anchored text").Wrap(true).Prop("width", "50%").AnchorTo("target", "below").AnchorFlip(true).SetID("popup"),
			widgets.Text("portalled text").Wrap(true).Prop("width", "50%").Prop("top", 6).Portal(true).SetID("portal"),
			widgets.Textarea("editor").AutoHeight(true).MinHeight(1).MaxHeight(6).SetID("editor"),
		).MaxWidth(19).AlignSelf("center")
	}
	newRuntime := func() *Runtime {
		r, err := LoadNode(makeTree(), map[string]any{"editor": "字字字字字字字字字"}, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(r.Close)
		return r
	}
	cached, oracle := newRuntime(), newRuntime()
	compare := func(w, h int) {
		t.Helper()
		mustPlace(t, cached, w, h)
		oracle.placeLayoutWithCache(w, h, nil)
		if a, b := encodeTree(t, cached.Root, true), encodeTree(t, oracle.Root, true); !bytes.Equal(a, b) {
			t.Fatalf("geometry mismatch at %dx%d\ncache: %s\nreference: %s", w, h, a, b)
		}
	}
	for _, width := range []int{16, 27, 16, 27, 9, 27} {
		compare(width, 12)
	}
	before := cached.measureCache.Stats()
	patch := func(id string, props map[string]any) {
		t.Helper()
		for _, r := range []*Runtime{cached, oracle} {
			if err := r.Patch(id, props); err != nil {
				t.Fatal(err)
			}
		}
		compare(27, 12)
	}
	patch("text", map[string]any{"wrap": "none"})
	patch("text", map[string]any{"border": "single", "text": "short", "padding": 1})
	for _, r := range []*Runtime{cached, oracle} {
		if err := r.Replace("tag", widgets.Column(widgets.Text("x"), widgets.Text("y"))); err != nil {
			t.Fatal(err)
		}
		if err := r.Set("editor", "some much longer content with a newline\nand wide 字字字 characters"); err != nil {
			t.Fatal(err)
		}
		if err := r.ScrollToBottom("scroll"); err != nil {
			t.Fatal(err)
		}
	}
	compare(27, 12)
	if after := cached.measureCache.Stats(); after.Hits <= before.Hits || after.Misses <= before.Misses {
		t.Fatalf("CoW did not reuse unaffected measurements or invalidate changes: %+v -> %+v", before, after)
	}
	beforeTheme, rev := cached.measureCache.Stats(), cached.themeRev
	for _, r := range []*Runtime{cached, oracle} {
		r.SetTheme(core.DraculaTheme())
	}
	compare(27, 12)
	if cached.themeRev != rev+1 || cached.measureCache.Stats().Misses != beforeTheme.Misses {
		t.Fatalf("theme revision or measurement independence lost: rev=%d, cache=%+v", cached.themeRev, cached.measureCache.Stats())
	}
}

func TestMeasureCacheStrictFocusRollbackDoesNotPublishLayout(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Column(
			widgets.Scroll(widgets.Text(rt.String("value")).SetID("target"), widgets.Text("tail").Height(10)).Height(2).SetID("scroll"),
			widgets.Button("popup").AnchorTo("target", "below").SetID("popup"),
		)
	}, map[string]any{"value": "before"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	mustPlace(t, r, 20, 12)
	cache, stats := r.measureCache, r.measureCache.Stats()
	root, rev := r.Root, r.Revision
	geometry := encodeTree(t, root, true)
	err = r.Batch(func() error {
		if err := r.Set("value", "changed"); err != nil {
			return err
		}
		r.stagedFocus = &focusIntent{id: "popup", strict: true}
		return r.ScrollToBottom("scroll")
	})
	if err == nil || !strings.Contains(err.Error(), "ui.focus") {
		t.Fatalf("strict focus into clipped anchor = %v", err)
	}
	if r.Root != root || r.Revision != rev || r.measureCache != cache || cache.Stats() != stats || !bytes.Equal(encodeTree(t, r.Root, true), geometry) {
		t.Fatal("failed preview changed the committed cache or geometry")
	}
}
