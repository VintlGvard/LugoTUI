package runtime

import (
	"errors"
	"reflect"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func assertTreeOwnership(t testing.TB, root *widgets.Node, nodes map[string]*widgets.Node) {
	t.Helper()
	pointers := make(map[*widgets.Node]bool)
	props := make(map[uintptr]bool)
	named := 0
	for node := range widgets.Ordered(root) {
		p := reflect.ValueOf(node.Props).Pointer()
		if pointers[node] || p != 0 && props[p] {
			t.Fatalf("shared node or writable props within tree: %q", node.ID)
		}
		if node.ID != "" {
			named++
			if nodes[node.ID] != node {
				t.Fatalf("index is not owned by current tree: %q", node.ID)
			}
		}
		pointers[node], props[p] = true, true
	}
	if named != len(nodes) {
		t.Fatalf("tree has %d named nodes, index has %d", named, len(nodes))
	}
}

func TestPrimitiveToggleDoesNotMutateSharedPropsOnRollback(t *testing.T) {
	r, err := LoadNode(widgets.Stopwatch().SetID("clock").Running(false), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	original := r.Root
	abort := errors.New("abort")
	if err := r.Batch(func() error {
		if err := r.Key(tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone)); err != nil {
			return err
		}
		if !widgets.Flag(r.Nodes["clock"], "running") {
			t.Fatal("interactive flag not visible within the transaction")
		}
		return abort
	}); !errors.Is(err, abort) {
		t.Fatal(err)
	}
	if r.Root != original || widgets.Flag(original, "running") {
		t.Fatal("rollback leaked the interactive running prop")
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if r.Root == original || widgets.Flag(original, "running") || !widgets.Flag(r.Root, "running") {
		t.Fatal("successful toggle did not publish an isolated prop map")
	}
}

func TestStagedPatchAndReplaceOwnCallerContainers(t *testing.T) {
	r, err := LoadNode(widgets.Column(widgets.Button("old").SetID("child")), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	replacement := widgets.Button("new").SetID("child")
	props := map[string]any{"keymap": map[string]any{"enter": ""}}
	if err := r.Batch(func() error {
		if err := r.Replace("child", replacement); err != nil {
			return err
		}
		if err := r.Patch("child", props); err != nil {
			return err
		}
		replacement.Text("outside write")
		props["keymap"].(map[string]any)["enter"] = "outside write"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got := widgets.Str(r.Nodes["child"], "text", ""); got != "new" {
		t.Fatalf("caller changed staged replacement: %q", got)
	}
}

func TestSnapshotOwnsPendingScrollIntent(t *testing.T) {
	r, err := LoadNode(widgets.Scroll(widgets.Text("one")).SetID("s"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.ScrollTo("s", 4); err != nil {
		t.Fatal(err)
	}
	abort := errors.New("abort")
	if err := r.Batch(func() error {
		r.State["s"].ScrollBox.Pending.Y = 99
		return abort
	}); !errors.Is(err, abort) {
		t.Fatal(err)
	}
	if got := r.State["s"].ScrollBox.Pending.Y; got != 4 {
		t.Fatalf("rollback retained mutated intent: %d", got)
	}
}

func TestInlineBindingDetachesKeymapBeforeWrite(t *testing.T) {
	keymap := map[string]any{"escape": "cancel"}
	node := widgets.Button("Apply").SetID("target").Prop("keymap", keymap).KeyDo("enter", func() {})
	r := &Runtime{}
	if err := r.bindInlineActions(node); err != nil {
		t.Fatal(err)
	}
	if len(keymap) != 1 || node.Props["keymap"].(map[string]any)["enter"] != "__inline:target:key:enter" {
		t.Fatalf("inline binding leaked into the previous keymap: %v", keymap)
	}
}

func TestFailedCommitKeepsOwnedLayoutAndState(t *testing.T) {
	r, err := LoadNode(widgets.Column(widgets.Input("name").SetID("entry"), widgets.Scroll(widgets.Text("line").Height(10)).SetID("s")), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(16, 5); err != nil {
		t.Fatal(err)
	}
	beforeRoot, beforeOverlay := r.Root, r.OverlayIndex()
	entryCache := r.Nodes["entry"].Cache
	beforeState := state.CloneWidgetState(r.State["s"])
	if err := r.Batch(func() error {
		if err := r.Patch("entry", map[string]any{"width": 4}); err != nil {
			return err
		}
		return r.ScrollToBottom("missing")
	}); err == nil {
		t.Fatal("invalid scroll target committed")
	}
	if r.Root != beforeRoot || r.overlayIndex != beforeOverlay || !reflect.DeepEqual(entryCache, r.Nodes["entry"].Cache) ||
		!reflect.DeepEqual(beforeState, r.State["s"]) {
		t.Fatal("rollback changed the committed tree, layout index, cache or scroll state")
	}
	assertTreeOwnership(t, r.Root, r.Nodes)
}

func TestAnchorLayoutDoesNotWriteDuringTransaction(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Text("target").SetID("target"),
		widgets.Box(widgets.Text("popover")).SetID("popover").AnchorTo("target", "below"),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(16, 5); err != nil {
		t.Fatal(err)
	}
	before, overlay := encodeTree(t, r.Root, true), r.overlayIndex
	abort := errors.New("abort")
	if err := r.Batch(func() error {
		if r.LayoutAnchors(1, 1) {
			t.Error("layout was allowed during a transaction")
		}
		return abort
	}); !errors.Is(err, abort) {
		t.Fatal(err)
	}
	if r.overlayIndex != overlay || string(before) != string(encodeTree(t, r.Root, true)) {
		t.Fatal("the old layout tree was overwritten")
	}
}
