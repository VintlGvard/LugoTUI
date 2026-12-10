package runtime

import (
	"reflect"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestSparseCommitCopiesOnlyEditedPaths(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Box(
			widgets.Button("Save").SetID("save").KeyDo("enter", func() {}),
			widgets.Text("next").SetID("neighbor"),
		).SetID("branch"),
		widgets.Scroll(widgets.Text("row")).SetID("sc"),
	).SetID("root"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(16, 5); err != nil {
		t.Fatal(err)
	}
	before, beforeState := r.Nodes, r.State
	oldKeymap := before["save"].Props["keymap"].(map[string]any)
	if err := r.Batch(func() error {
		if err := r.Patch("save", map[string]any{"text": "Updated"}); err != nil {
			return err
		}
		return r.Patch("save", map[string]any{"width": 10})
	}); err != nil {
		t.Fatal(err)
	}
	assertTreeOwnership(t, r.Root, r.Nodes)
	for _, id := range []string{"root", "branch", "save"} {
		if r.Nodes[id] == before[id] || r.Nodes[id].Cache.IntrinsicValid {
			t.Fatalf("%q was shared or retained a stale measure cache", id)
		}
	}
	for _, id := range []string{"neighbor", "sc"} {
		if r.Nodes[id] != before[id] || r.State[id] != beforeState[id] {
			t.Fatalf("untouched node/state %q was cloned", id)
		}
	}
	if before["save"].Props["text"] != "Save" ||
		reflect.ValueOf(r.Nodes["save"].Props["keymap"]).Pointer() == reflect.ValueOf(oldKeymap).Pointer() {
		t.Fatal("patch or inline keymap write aliases an earlier revision")
	}
}

func TestCowFinalReplacementAssignsGeneratedIDsAgainstGlobalIndex(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Box().SetID("branch"),
		widgets.Text("reserved").SetID("branch.text_0"),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	reserved := r.Nodes["branch.text_0"]
	if err := r.Replace("branch", widgets.Box(widgets.Text("generated"))); err != nil {
		t.Fatal(err)
	}
	if r.Nodes["branch.text_0"] != reserved || r.Nodes["branch.text_0_2"] == nil {
		t.Fatal("generated ID did not account for the unrelated reserved ID")
	}
	assertTreeOwnership(t, r.Root, r.Nodes)
}

func TestCowRejectsGlobalTextBudgetBeforePublication(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Text(strings.Repeat("x", 300_000)).SetID("a"),
		widgets.Text("unmodified").SetID("b"),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	before, rev := r.Root, r.Revision
	err = r.Patch("b", map[string]any{"text": strings.Repeat("x", 800_000)})
	if err == nil || !strings.Contains(err.Error(), "tree text exceeds") || r.Root != before || r.Revision != rev {
		t.Fatalf("over-budget patch leaked or returned the wrong error: %v", err)
	}
}

func TestCowLuaRevalidatesReferencesWhenActionTableChanges(t *testing.T) {
	r, err := Load(`
local ui = require("ui")
local actions = { keep = function() end }
actions.change = function()
  actions.keep = nil
  ui.patch("caption", {text = "after"})
end
return {
  view = ui.column {
    ui.button {id = "button", text = "Keep", on_click = "keep"},
    ui.text {id = "caption", text = "before"}
  },
  actions = actions
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Action("change", nil); err == nil || !strings.Contains(err.Error(), "unknown action: keep") {
		t.Fatalf("removed Lua action accepted: %v", err)
	}
	if !r.hasLuaAction("keep") || widgets.Str(r.Nodes["caption"], "text", "") != "before" {
		t.Fatal("rollback leaked Lua action table or patch")
	}
}

func TestPatchPreservesAnonymousLuaAncestorsAndSiblings(t *testing.T) {
	r, err := Load(`return {view = ui.column {
		ui.box {ui.text {id = "leaf", text = "before"}},
		ui.text {id = "sibling", text = "keep"}
	}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	sibling := r.Nodes["sibling"]
	if err := r.Patch("leaf", map[string]any{"text": "after"}); err != nil {
		t.Fatal(err)
	}
	if r.Root.Type != "column" || len(r.Root.Children) != 2 || r.Root.Children[0].Type != "box" ||
		r.Root.Children[0].Children[0] != r.Nodes["leaf"] || r.Root.Children[1] != sibling || r.Nodes["sibling"] != sibling {
		t.Fatal("patch detached an anonymous ancestor or a named sibling")
	}
}

func TestCowReplaceUpdatesIDsAndPreservesNeighbor(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Box(widgets.Input("name").SetID("removed")).SetID("branch"),
		widgets.Button("outside").SetID("outside"),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	outside := r.Nodes["outside"]
	if err := r.Batch(func() error {
		if err := r.Replace("branch", widgets.Box(widgets.Input("name").SetID("added")).SetID("replacement")); err != nil {
			return err
		}
		return r.Patch("added", map[string]any{"width": 8})
	}); err != nil {
		t.Fatal(err)
	}
	if r.Nodes["outside"] != outside || r.Nodes["branch"] != nil || r.Nodes["removed"] != nil ||
		r.State["removed"] != nil || r.Nodes["added"] == nil || widgets.Num(r.Nodes["added"], "width", 0) != 8 {
		t.Fatal("replace failed to update only the affected subtree and indexes")
	}
	assertTreeOwnership(t, r.Root, r.Nodes)
}
