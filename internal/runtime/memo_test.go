package runtime

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestMemoReusesOwnedTreeStateAndInlineActions(t *testing.T) {
	var clicks, keys []int
	var builds int
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		value := rt.Int("value")
		var authored *widgets.Node
		part := rt.Memo(fmt.Sprintf("editor:%d", rt.Int("version")), func() *widgets.Node {
			builds++
			authored = widgets.Column(
				widgets.Input("name").SetID("entry"),
				widgets.Button("run").SetID("button").OnClickDo(func() { clicks = append(clicks, value) }).
					KeyDo("ctrl+x", func() { keys = append(keys, value) }),
			).SetID("section")
			return authored
		})
		if authored != nil {
			authored.Children[1].Props["text"] = "mutated after Memo"
			authored.Children[1] = widgets.Text("alien")
		}
		return widgets.Box(part, widgets.Textf("%d", value))
	}, map[string]any{"value": 1, "name": "first"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	part, button, editor := r.Nodes["section"], r.Nodes["button"], r.State["entry"]
	if got := widgets.Str(button, "text", ""); got != "run" {
		t.Fatalf("memo retained caller-owned containers: %q", got)
	}
	editor.Cursor = 2
	if err := r.Set("value", 2); err != nil {
		t.Fatal(err)
	}
	if builds != 1 || r.Nodes["section"] != part || r.Nodes["button"] != button || r.State["entry"] != editor {
		t.Fatal("hit rebuilt description or widget state")
	}
	if err := r.Set("name", "👩‍💻"); err != nil {
		t.Fatal(err)
	}
	if s := r.State["entry"]; s == editor || s.Value != "👩‍💻" || s.Cursor != 1 || editor.Value != "first" {
		t.Fatalf("bind did not synchronize with CoW: %+v; previous=%+v", s, editor)
	}
	for range 2 {
		for _, name := range []string{"__inline:button:on_click", "__inline:button:key:ctrl+x"} {
			if err := r.Action(name, nil); err != nil {
				t.Fatal(err)
			}
		}
		if err := r.Set("version", 1); err != nil {
			t.Fatal(err)
		}
	}
	if builds != 2 || fmt.Sprint(clicks) != "[1 2]" || fmt.Sprint(keys) != "[1 2]" {
		t.Fatalf("builds=%d, click closures=%v, key closures=%v", builds, clicks, keys)
	}
	assertTreeOwnership(t, r.Root, r.Nodes)
}

func TestMemoManualReconcileInBatchDoesNotReplaceCommittedCache(t *testing.T) {
	builds := 0
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return rt.Memo("custom", func() *widgets.Node {
			builds++
			return (&widgets.Node{Type: "custom"}).SetID("custom")
		})
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	original := r.Root
	original.Cache.CustomCursorX, original.Cache.CustomCursorSet = 1, true
	manual := func() error {
		if err := r.ReconcileTree((&widgets.Node{Type: "custom"}).SetID("custom")); err != nil {
			return err
		}
		r.Root.Cache.CustomCursorX = 2
		return nil
	}
	if err := r.transact(manual, func() error {
		if r.Root != original || builds != 1 {
			t.Error("intermediate tree invalidated the committed memo")
		}
		return fmt.Errorf("reject final tree")
	}); err == nil || err.Error() != "reject final tree" {
		t.Fatalf("transaction error = %v", err)
	}
	if r.Root != original || original.Cache.CustomCursorX != 1 {
		t.Fatal("intermediate cursor state leaked into the committed tree")
	}
	if err := r.Batch(manual); err != nil {
		t.Fatal(err)
	}
	if r.Root != original || builds != 1 {
		t.Fatal("replacing the intermediate tree should not rebuild the memo")
	}
}

func TestMemoBoundsMarkerOccurrencesBeforeAssembly(t *testing.T) {
	_, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		part := rt.Memo("part", func() *widgets.Node { return widgets.Text("a") })
		children := make([]*widgets.Node, core.MaxNodes/2+1)
		for i := range children {
			children[i] = part
		}
		return widgets.Column(widgets.Column(children...), widgets.Column(children...))
	}, nil, nil, false)
	if err == nil || !strings.Contains(err.Error(), "memo tree exceeds limits") {
		t.Fatalf("expected bounded capture, got %v", err)
	}
}

func TestMemoObserversSeeCommittedAnchorGeometry(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Column(
			widgets.Text("target").SetID("target").Size(3, 1).Absolute(rt.Int("left"), 0),
			rt.Memo("tip", func() *widgets.Node {
				return widgets.Overlay(widgets.Text("detail")).SetID("tip").Size(8, 2).AnchorTo("target", "below")
			}),
		)
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := r.Layout(20, 8); err != nil {
		t.Fatal(err)
	}
	tip := r.Nodes["tip"]
	before := tip.Rect.X
	observedX := -1
	r.StateObservers = append(r.StateObservers, func(string, any, any) {
		observedX = tip.Rect.X
	})
	if err := r.Set("left", 4); err != nil {
		t.Fatal(err)
	}
	if tip.Rect.X != before+4 || observedX != tip.Rect.X {
		t.Fatalf("observer saw anchor X=%d, want committed X=%d (before=%d)", observedX, tip.Rect.X, before)
	}
}

func TestMemoRollbackAndSweep(t *testing.T) {
	builds := map[int]int{}
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		version := rt.Int("version")
		scroll := rt.Memo("scroll", func() *widgets.Node {
			return widgets.Scroll(widgets.Text("row").Height(10)).SetID("scroll").Height(2)
		})
		part := rt.Memo(fmt.Sprintf("version:%d", version), func() *widgets.Node {
			builds[version]++
			return widgets.Button("target").SetID("target")
		})
		if rt.Bool("panic") {
			panic("after Memo")
		}
		if rt.Bool("duplicate") {
			return widgets.Column(scroll, part, part)
		}
		if rt.Bool("invalid") {
			return widgets.Column(scroll, part, widgets.Text("bad").SetID("target"))
		}
		if rt.Bool("absent") {
			return widgets.Column(scroll)
		}
		return widgets.Column(scroll, part)
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := r.Layout(20, 8); err != nil {
		t.Fatal(err)
	}
	root, part, scroll, rev := r.Root, r.Nodes["target"], r.State["scroll"], r.Revision
	before := encodeTree(t, root, true)
	for _, key := range []string{"duplicate", "invalid"} {
		if err := r.Update(map[string]any{"version": 1, key: true}); err == nil || !strings.Contains(err.Error(), "duplicate") {
			t.Fatalf("%s did not reject render: %v", key, err)
		}
	}
	func() {
		defer func() {
			if got := recover(); got != "after Memo" {
				t.Fatalf("panic = %v", got)
			}
		}()
		_ = r.Update(map[string]any{"version": 1, "panic": true})
	}()
	if err := r.Batch(func() error {
		if err := r.Set("version", 1); err != nil {
			return err
		}
		if err := r.ScrollToBottom("scroll"); err != nil {
			return err
		}
		return r.ScrollTo("missing", 1)
	}); err == nil || !strings.Contains(err.Error(), "scroll target") {
		t.Fatalf("late scroll failure: %v", err)
	}
	if r.Root != root || r.Nodes["target"] != part || r.Revision != rev || r.Int("version") != 0 ||
		!bytes.Equal(encodeTree(t, root, true), before) || scroll.ScrollBox.Pending != nil || r.State["scroll"].ScrollBox.Pending != nil {
		t.Fatal("failed render modified committed tree, scroll, revision or model")
	}
	if err := r.Set("version", 0); err != nil {
		t.Fatal(err)
	}
	if builds[0] != 1 || r.Nodes["target"] != part {
		t.Fatal("failed render displaced last successful cache")
	}
	if err := r.Set("version", 1); err != nil {
		t.Fatal(err)
	}
	if builds[1] != 5 {
		t.Fatalf("failed render published a cache entry: builds=%v", builds)
	}
	for _, absent := range []bool{true, false} {
		if err := r.Set("absent", absent); err != nil {
			t.Fatal(err)
		}
	}
	if builds[1] != 6 {
		t.Fatalf("unattached key was not swept: builds=%v", builds)
	}
}

func TestMemoGeneratedIDsMatchFullReconcile(t *testing.T) {
	const collisionID = "root.box_0.text_0"
	builds := 0
	view := func(memo bool) func(*Runtime) *widgets.Node {
		return func(rt *Runtime) *widgets.Node {
			inner := func() *widgets.Node { return widgets.Text("nested") }
			outer := func() *widgets.Node {
				if memo {
					builds++
					return widgets.Box(rt.Memo("nested", inner), widgets.Input("name"))
				}
				return widgets.Box(inner(), widgets.Input("name"))
			}
			var section *widgets.Node
			if memo {
				section = rt.Memo("outer", outer)
			} else {
				section = outer()
			}
			root := widgets.Column()
			if rt.Bool("move") {
				root.Add(widgets.Text("before").SetID("before"))
			}
			root.Add(section)
			if rt.Bool("collide") {
				root.Add(widgets.Text("explicit").SetID(collisionID))
			}
			return root
		}
	}
	memo, err := LoadViewFunc(view(true), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(memo.Close)
	plain, err := LoadViewFunc(view(false), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(plain.Close)
	for _, patch := range []map[string]any{
		{"collide": true}, {"move": true}, {"collide": false}, {"move": false}, {"name": "new"},
	} {
		for _, r := range []*Runtime{memo, plain} {
			if err := r.Update(patch); err != nil {
				t.Fatal(err)
			}
		}
		got, want := encodeTree(t, memo.Root, false), encodeTree(t, plain.Root, false)
		if !bytes.Equal(got, want) || memo.Focus != plain.Focus {
			t.Fatalf("Memo diverged after %v: %s (focus %q) != %s (focus %q)", patch, got, memo.Focus, want, plain.Focus)
		}
		assertTreeOwnership(t, memo.Root, memo.Nodes)
	}
	if builds != 1 {
		t.Fatalf("ID reassignment re-executed builder %d times", builds)
	}
}

func TestMemoRechecksActionRefsAndCombinedBudgets(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		label := rt.Memo("label", func() *widgets.Node {
			return widgets.Text(strings.Repeat("x", core.MaxText/2)).SetID("label")
		})
		button := rt.Memo("button", func() *widgets.Node {
			return widgets.Button("use action", "__inline:source:on_click").SetID("button")
		})
		root := widgets.Column(label, button)
		if !rt.Bool("no_action") {
			root.Add(widgets.Button("action").SetID("source").OnClickDo(func() {}))
		}
		if rt.Bool("big") {
			root.Add(widgets.Text(strings.Repeat("y", core.MaxText/2)))
		}
		return root
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	root := r.Root
	for _, tc := range []struct{ key, message string }{{"no_action", "unknown action"}, {"big", "tree text exceeds"}} {
		err := r.Set(tc.key, true)
		if err == nil || !strings.Contains(err.Error(), tc.message) || r.Root != root {
			t.Fatalf("%s was not rejected: %v", tc.key, err)
		}
		if detail, ok := err.(*core.NodeError); ok && detail.NodeRef != nil {
			t.Fatal("validation diagnostic exposed a committed node")
		}
	}
}

func TestMemoKeepsCommittedGeometryAndCacheAfterLateFailure(t *testing.T) {
	var builds int
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Column(
			rt.Memo("scroll", func() *widgets.Node {
				return widgets.Scroll(
					widgets.Text("").Bind("label").SetID("trigger").Height(1),
					widgets.Text("tail").Height(12),
				).SetID("scroll").Height(2)
			}),
			rt.Memo("popup", func() *widgets.Node {
				return widgets.Button("popup").SetID("popup").Size(7, 1).AnchorTo("trigger", "below")
			}),
			rt.Memo(fmt.Sprintf("version:%d", rt.Int("version")), func() *widgets.Node {
				builds++
				return widgets.Text("versioned")
			}),
		)
	}, map[string]any{"label": "before"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := r.Layout(20, 8); err != nil {
		t.Fatal(err)
	}
	root, trigger, popup, rev := r.Root, r.Nodes["trigger"], r.Nodes["popup"], r.Revision
	before := encodeTree(t, root, true)
	mutate := func() error {
		if err := r.Update(map[string]any{"version": 1, "label": "after"}); err != nil {
			return err
		}
		return r.ScrollToBottom("scroll")
	}
	if err := r.Batch(func() error {
		r.stagedFocus = &focusIntent{id: "popup", strict: true}
		return mutate()
	}); err == nil || !strings.Contains(err.Error(), "ui.focus") {
		t.Fatalf("strict focus into detached anchor: %v", err)
	}
	func() {
		defer func() {
			if got := recover(); got != "late panic" {
				t.Fatalf("panic = %v", got)
			}
		}()
		_ = r.transact(mutate, func() error {
			if r.memo.entries["version:0"] == nil || r.memo.entries["version:1"] != nil {
				t.Fatal("memo table published before finalization")
			}
			panic("late panic")
		})
	}()
	if r.Root != root || r.Revision != rev || r.Nodes["trigger"] != trigger || !bytes.Equal(encodeTree(t, root, true), before) ||
		trigger.Cache.LayoutText != "before" || popup.Cache.AnchorUnresolved || r.String("label") != "before" || r.State["scroll"].ScrollBox.Pending != nil {
		t.Fatal("late failure changed committed layout, model or scroll state")
	}
	if err := r.Batch(mutate); err != nil {
		t.Fatal(err)
	}
	if r.Nodes["trigger"] != trigger || trigger.Cache.LayoutText != "after" || !popup.Cache.AnchorUnresolved || builds != 4 {
		t.Fatalf("successful retry did not publish geometry and cache: %q, unresolved=%t, builds=%d", trigger.Cache.LayoutText, popup.Cache.AnchorUnresolved, builds)
	}
}

func TestMemoRejectsDuplicateAndExpandedTreeLimits(t *testing.T) {
	for _, tc := range []struct {
		name, message string
		view          func(*Runtime) *widgets.Node
	}{
		{"duplicate call", "duplicate memo key", func(rt *Runtime) *widgets.Node {
			build := func() *widgets.Node { return widgets.Text("label") }
			return widgets.Box(rt.Memo("label", build), rt.Memo("label", build))
		}},
		{"nested duplicate", "duplicate memo key", func(rt *Runtime) *widgets.Node {
			inner := func() *widgets.Node { return widgets.Text("label") }
			outer := rt.Memo("outer", func() *widgets.Node { return rt.Memo("inner", inner) })
			if rt.Bool("attach_again") {
				return widgets.Box(outer, rt.Memo("inner", inner))
			}
			return outer
		}},
		{"nodes", "tree exceeds limits", func(rt *Runtime) *widgets.Node {
			part := rt.Memo("part", func() *widgets.Node {
				children := make([]*widgets.Node, core.MaxNodes-2)
				for i := range children {
					children[i] = widgets.Text("label")
				}
				return widgets.Box(children...)
			})
			root := widgets.Box(part)
			if rt.Bool("attach_again") {
				root.Add(widgets.Text("overflow"))
			}
			return root
		}},
		{"depth", "tree exceeds limits", func(rt *Runtime) *widgets.Node {
			part := rt.Memo("part", func() *widgets.Node {
				root := widgets.Text("deep")
				for range core.MaxDepth {
					root = widgets.Box(root)
				}
				return root
			})
			if rt.Bool("attach_again") {
				return widgets.Box(part)
			}
			return part
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := LoadViewFunc(tc.view, nil, nil, false)
			if r != nil {
				t.Cleanup(r.Close)
				root := r.Root
				err = r.Set("attach_again", true)
				if r.Root != root {
					t.Fatal("invalid render committed a new root")
				}
			}
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("want %q in validation error, got %v", tc.message, err)
			}
		})
	}
}
