package runtime

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestEditorSpansValidateEffectiveTextAndPatchAtomically(t *testing.T) {
	for _, spans := range [][]core.EditorSpan{
		{{Start: -1, End: 1}},
		{{Start: 1, End: 1}},
		{{Start: 1, End: 9}},
		{{Start: 2, End: 4}},
		{{Start: 5, End: 7}},
		{{Start: 0, End: 4, Atomic: true}, {Start: 1, End: 7, Atomic: true}},
		make([]core.EditorSpan, 257),
	} {
		_, err := LoadNode(widgets.NewNode("input").SetID("edit").Text("other").Bind("draft").EditorSpans(spans...), map[string]any{"draft": "a界éz"}, nil, false)
		var prop *core.NodeError
		if !errors.As(err, &prop) || prop.Property != "editor_spans" || strings.Contains(err.Error(), "a界éz") {
			t.Errorf("invalid span %+v: %v", spans[0], err)
		}
	}
	span := core.EditorSpan{Start: 1, End: 7, Atomic: true, Tag: "token"}
	declared := []core.EditorSpan{span}
	r, err := LoadNode(widgets.NewNode("input").SetID("edit").Text("a界éz").Bind("draft").EditorSpans(declared...), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	declared[0].Tag = "caller-owned slice"
	read := r.EditorSpans("edit")
	read[0].Tag = "caller-owned result"
	if want := []core.EditorSpan{span}; !slices.Equal(r.EditorSpans("edit"), want) {
		t.Fatalf("declaration or getter aliased editor state: %v", r.EditorSpans("edit"))
	}
	if err := r.Paste("б"); err != nil {
		t.Fatal(err)
	}
	want := []core.EditorSpan{{Start: 3, End: 9, Atomic: true, Tag: "token"}}
	if err := r.Patch("edit", map[string]any{"width": 5}); err != nil || !slices.Equal(r.EditorSpans("edit"), want) {
		t.Fatalf("unrelated CoW patch changed live ranges: %v (%v)", r.EditorSpans("edit"), err)
	}
	stateBefore := state.CloneWidgetState(r.State["edit"])
	rev := r.Revision
	packet := fmt.Sprintf(`{"revision":%d,"operations":[{"op":"patch","id":"edit","props":{"width":6}},{"op":"patch","id":"edit","props":{"editor_spans":[{"start":4,"end":9}]}}]}`, rev)
	if err := r.ApplyJSON([]byte(packet)); err == nil || !strings.Contains(err.Error(), "operations[2]") || !strings.Contains(err.Error(), "grapheme boundary") {
		t.Fatalf("invalid span patch: %v", err)
	}
	if r.Revision != rev || widgets.Num(r.Nodes["edit"], "width", 0) != 5 || !reflect.DeepEqual(state.CloneWidgetState(r.State["edit"]), stateBefore) {
		t.Fatal("invalid patch partially committed")
	}
	if err := r.Set("draft", "next"); err != nil {
		t.Fatal(err)
	}
	if got := r.EditorSpans("edit"); len(got) != 0 || r.State["edit"].Value != "next" {
		t.Fatalf("external model replacement reused stale spans: %v", got)
	}
	if err := r.Patch("edit", map[string]any{"editor_spans": []core.EditorSpan{{Start: 0, End: 4, Tag: "new"}}}); err != nil {
		t.Fatal(err)
	}
	if got := r.EditorSpans("edit"); len(got) != 1 || got[0].Tag != "new" {
		t.Fatalf("new declaration on replaced model: %v", got)
	}
}

func TestEditorSpansSurviveMemoAndRejectedViewEdit(t *testing.T) {
	const initial = "a界éz"
	span := core.EditorSpan{Start: 1, End: 7, Atomic: true, Tag: "chip"}
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		if strings.Contains(rt.String("draft"), "!") {
			return nil
		}
		return widgets.NewNode("column", rt.Memo("editor", func() *widgets.Node {
			return widgets.NewNode("textarea").SetID("edit").Bind("draft").EditorSpans(span)
		}), widgets.NewNode("text").Text(rt.String("label")))
	}, map[string]any{"draft": initial}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Paste("б"); err != nil {
		t.Fatal(err)
	}
	if err := r.Set("label", "unrelated render"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModShift)); err != nil {
		t.Fatal(err)
	}
	before := state.CloneWidgetState(r.State["edit"])
	rev := r.Revision
	if err := r.Paste("!"); err == nil || !strings.Contains(err.Error(), "nil root") {
		t.Fatalf("rejected ViewFunc: %v", err)
	}
	if r.Revision != rev || r.String("draft") != "б"+initial || !reflect.DeepEqual(before, state.CloneWidgetState(r.State["edit"])) {
		t.Fatal("rejected edit did not preserve selection, text, or history")
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlZ, 0, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if got := r.EditorSpans("edit"); !slices.Equal(got, []core.EditorSpan{span}) || r.String("draft") != initial {
		t.Fatalf("undo after rejection: %v, %q", got, r.String("draft"))
	}
}

func TestEditorSpansLuaReadClearAndRollback(t *testing.T) {
	r, err := Load(`return {
		view = ui.input{id='edit', text='a界z', editor_spans={{start=1,['end']=4,atomic=true,tag='界-chip'}}},
		actions = {
			read = function() local span = ui.editor_spans('edit')[1]; ui.set('mark', span.tag); ui.set('start', span.start) end,
			bad = function() ui.patch('edit', {editor_spans={{start=4,['end']=5}}}); ui.set('other', 'not committed') end,
			clear = function() ui.patch('edit', {editor_spans={}}) end,
		},
	}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Paste("я"); err != nil {
		t.Fatal(err)
	}
	if err := r.Action("read", nil); err != nil || r.String("mark") != "界-chip" || r.Int("start") != 3 {
		t.Fatalf("Lua live spans: %v, %v", r.Data, err)
	}
	if err := r.Action("bad", nil); err == nil || r.Data["other"] != nil || len(r.EditorSpans("edit")) != 1 {
		t.Fatalf("Lua invalid range rollback: %v, %v", r.Data, err)
	}
	if err := r.Action("clear", nil); err != nil || len(r.EditorSpans("edit")) != 0 {
		t.Fatalf("Lua empty array did not clear marks: %v", err)
	}
}

func TestEditorSpansGraphemeJoinAtEdge(t *testing.T) {
	for _, atomic := range []bool{false, true} {
		r, err := LoadNode(widgets.NewNode("input").SetID("edit").Text("ez").EditorSpans(core.EditorSpan{Start: 0, End: 1, Atomic: atomic}), nil, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(r.Close)
		if err := r.Key(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone)); err != nil {
			t.Fatal(err)
		}
		err = r.Paste("\u0301")
		span := r.EditorSpans("edit")[0]
		if atomic {
			if err == nil || r.State["edit"].Value != "ez" || span.End != 1 || len(r.State["edit"].Undo) != 0 {
				t.Fatalf("edit split atomic extent: %v (%v)", span, err)
			}
		} else if err != nil || r.State["edit"].Value != "éz" || span.End != 3 {
			t.Fatalf("styling lost the combined grapheme: %v (%v)", span, err)
		}
	}
}
