package runtime

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type canonicalNode struct {
	ID, Type   string
	Props      map[string]any
	Children   []canonicalNode
	Rect, Clip core.Rect
}

func canonicalTree(n *widgets.Node, geometry bool) canonicalNode {
	out := canonicalNode{ID: n.ID, Type: n.Type, Props: n.Props}
	if geometry {
		out.Rect, out.Clip = n.Rect, n.Clip
	}
	for _, child := range n.Children {
		out.Children = append(out.Children, canonicalTree(child, geometry))
	}
	return out
}

func encodeTree(t testing.TB, n *widgets.Node, geometry bool) []byte {
	t.Helper()
	data, err := json.Marshal(canonicalTree(n, geometry))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func differentialRuntime(t testing.TB, mode byte) *Runtime {
	t.Helper()
	dialog := widgets.Modal("dialog", "", widgets.Button("ok").SetID("ok")).Size(8, 3).Hidden(true)
	if mode == 1 {
		dialog.AnchorTo("target", "right")
	}
	tree := widgets.Column(
		widgets.Input("name").SetID("entry"),
		widgets.Scroll(widgets.Text("target").SetID("target").Height(2), widgets.Text("tail").Height(12)).SetID("sc").Height(3),
		widgets.Grid(widgets.Row(widgets.Button("save").SetID("save").KeyDo("enter", func() {})).FlexWrap(true)).SetID("slot"),
		dialog,
	).SetID("root")
	var r *Runtime
	var err error
	if mode == 2 {
		r, err = Load(`return {view = ui.column {
			ui.input {id="entry", bind="name"},
			ui.scroll {id="sc", height=3, ui.box {ui.text {id="target", text="target", height=2}}, ui.text {text="tail", height=12}},
			ui.grid {id="slot", ui.row {flex_wrap=true, ui.button {id="save", text="save"}}},
			ui.overlay {id="dialog", modal=true, hidden=true, ui.button {id="ok"}}
		}}`)
	} else {
		r, err = LoadNode(tree, nil, nil, false)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	r.SetClock(core.NewVirtualClock(time.Time{}))
	if err := r.ScrollTo("sc", 1); err != nil {
		t.Fatal(err)
	}
	return r
}

func differentialOp(value byte) widgets.Operation {
	switch value % 14 {
	case 0:
		return widgets.Operation{ID: "target", Props: map[string]any{"text": fmt.Sprintf("line %d\nnext", value), "height": int(value%5 + 1)}}
	case 1:
		return widgets.Operation{ID: "save", Props: map[string]any{"keymap": nil}}
	case 2:
		return widgets.Operation{ID: "slot", Replace: true, Tree: widgets.Box(widgets.Button("replace").SetID("save").KeyDo("space", func() {}))}
	case 3:
		return widgets.Operation{ID: "entry", Props: map[string]any{"bind": fmt.Sprintf("name%d", value%4)}}
	case 4:
		return widgets.Operation{ID: "dialog", Props: map[string]any{"hidden": value%5 == 0}}
	case 5:
		return widgets.Operation{ID: "sc", Props: map[string]any{"sticky_bottom": value%5 == 0, "overflow_x": true}}
	case 6:
		return widgets.Operation{ID: "slot", Replace: true, Tree: widgets.Box(widgets.Text("duplicate").SetID("entry"))}
	case 7:
		return widgets.Operation{ID: "target", Props: map[string]any{"bad_prop": true}}
	case 8:
		return widgets.Operation{ID: "target", Props: map[string]any{"anchor": map[string]any{"target": "dialog"}}}
	case 9:
		return widgets.Operation{ID: "slot", Replace: true, Tree: widgets.Box(widgets.Text("generated"), widgets.Input("name"))}
	case 10:
		return widgets.Operation{ID: "slot", Replace: true, Tree: widgets.Text("renamed").SetID("replacement")}
	case 12:
		return widgets.Operation{ID: "target", Props: map[string]any{"height": nil, "text": "wide 界界界界 text wraps into several lines", "wrap": "word"}}
	case 13:
		return widgets.Operation{ID: "target", Props: map[string]any{"padding": int(value % 3), "width": "70%"}}
	default:
		return widgets.Operation{ID: "entry", Props: map[string]any{"on_change": "unknown"}}
	}
}

func compareDifferentialLayout(t testing.TB, actual, reference *Runtime, w, h int) {
	t.Helper()
	for _, r := range []*Runtime{actual, reference} {
		assertTreeOwnership(t, r.Root, r.Nodes)
	}
	if err := actual.Layout(w, h); err != nil {
		t.Fatal(err)
	}
	reference.screenSize = viewportSize{w, h, true}
	reference.placeLayoutWithCache(w, h, nil)
	if reference.hasAnchors {
		reference.ReconcileFocus()
	}
	gotSnapshot, gotErr := actual.Snapshot()
	wantSnapshot, wantErr := reference.Snapshot()
	if gotErr != nil || wantErr != nil || !bytes.Equal(gotSnapshot, wantSnapshot) ||
		!bytes.Equal(encodeTree(t, actual.Root, true), encodeTree(t, reference.Root, true)) ||
		!reflect.DeepEqual(state.CloneStateMap(actual.State), state.CloneStateMap(reference.State)) ||
		!reflect.DeepEqual(actual.Data, reference.Data) || !reflect.DeepEqual(actual.focusStack, reference.focusStack) {
		t.Fatalf("committed runtimes differ at %dx%d: snapshot errors %v, %v; focus %q, %q", w, h, gotErr, wantErr, actual.Focus, reference.Focus)
	}
}

func TestReplaceIndexesSurviveLateRollback(t *testing.T) {
	load := func() *Runtime {
		root := widgets.Column(widgets.Box(widgets.Input("a").SetID("old")).SetID("slot"),
			widgets.Button("stay").SetID("stay")).SetID("root").ZIndex(3)
		r, err := LoadNode(root, map[string]any{"a": "original", "b": "new"}, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.Close() })
		return r
	}
	r, reference := load(), load()
	replace := func(tree *widgets.Node) {
		t.Helper()
		ops := []widgets.Operation{{ID: "slot", Replace: true, Tree: tree}}
		r.Staged = ops
		if err := r.Commit(); err != nil {
			t.Fatal(err)
		}
		if err := commitReference(reference, ops); err != nil {
			t.Fatal(err)
		}
		compareDifferentialLayout(t, r, reference, 32, 8)
	}
	replace(widgets.Box(widgets.Input("b").SetID("edit")).SetID("slot"))
	index, overlay := r.treeIndex, r.overlayIndex
	wantIDs := map[string]struct{}{"edit": {}}
	if index == nil || index.hasOverlays || !reflect.DeepEqual(index.boundIDs, wantIDs) {
		t.Fatalf("incorrect root-only index: %+v", index)
	}
	full := widgets.BuildOverlayIndex(r.Root, overlay.Rev, overlay.ScrollDigest)
	if !reflect.DeepEqual(overlay.Entries, full.Entries) || len(overlay.Modals) != 0 {
		t.Fatal("root-only overlay differs from full traversal")
	}
	dialog := widgets.Modal("slot", "confirm", widgets.Input("a").SetID("modalEdit")).Size(16, 5)
	err := r.Batch(func() error {
		return r.Batch(func() error {
			if err := r.Replace("slot", dialog); err != nil {
				return err
			}
			return r.ScrollTo("missing", 1)
		})
	})
	if err == nil || !strings.Contains(err.Error(), "missing") || r.treeIndex != index || r.overlayIndex != overlay ||
		index.hasOverlays || !reflect.DeepEqual(index.boundIDs, wantIDs) {
		t.Fatalf("failed commit changed indexes: %v, %+v", err, index)
	}
	compareDifferentialLayout(t, r, reference, 18, 6)
	replace(dialog)
	if r.treeIndex == nil || !r.treeIndex.hasOverlays || r.Focus != "modalEdit" ||
		!reflect.DeepEqual(r.treeIndex.boundIDs, map[string]struct{}{"modalEdit": {}}) {
		t.Fatalf("retry lost bindings or modal focus: %+v, %q", r.treeIndex, r.Focus)
	}
}

func FuzzCommitMatchesFullClone(f *testing.F) {
	for _, seed := range [][]byte{{0, 0}, {0, 0, 3, 5, 4}, {1, 1, 0, 2, 1, 6}, {1, 9, 10, 4, 8}, {0, 6, 2, 5, 7, 11}, {2, 0, 9, 0, 4}, {2, 12, 13, 0, 12, 6}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}
		mode := data[0] % 3
		actual, reference := differentialRuntime(t, mode), differentialRuntime(t, mode)
		compareDifferentialLayout(t, actual, reference, 24, 8)
		sizes := [...][2]int{{24, 8}, {13, 6}, {35, 12}}
		for i := 1; i < min(len(data), 49); {
			end := min(len(data), i+1+int(data[i]%4))
			ops := make([]widgets.Operation, 0, end-i)
			for _, value := range data[i:end] {
				ops = append(ops, differentialOp(value))
			}
			i = end
			old := actual.Root
			oldDescription := encodeTree(t, old, false)
			oldLayout := encodeTree(t, old, true)
			oldState := state.CloneStateMap(actual.State)
			oldOverlay, oldRevision := actual.overlayIndex, actual.Revision
			oldMeasureCache := actual.measureCache
			oldMeasureStats := oldMeasureCache.Stats()
			actual.Staged = ops
			got, want := actual.Commit(), commitReference(reference, ops)
			if (got == nil) != (want == nil) {
				t.Fatalf("commit outcomes: actual=%v reference=%v", got, want)
			}
			if !bytes.Equal(oldDescription, encodeTree(t, old, false)) {
				t.Fatal("commit changed the previous tree description")
			}
			if got != nil && (actual.Root != old || actual.Revision != oldRevision || actual.overlayIndex != oldOverlay ||
				actual.measureCache != oldMeasureCache || actual.measureCache.Stats() != oldMeasureStats ||
				!bytes.Equal(oldLayout, encodeTree(t, old, true)) || !reflect.DeepEqual(oldState, state.CloneStateMap(actual.State))) {
				t.Fatalf("rejected commit changed runtime: %v", got)
			}
			size := sizes[data[end-1]%byte(len(sizes))]
			compareDifferentialLayout(t, actual, reference, size[0], size[1])
		}
	})
}
