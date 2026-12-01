package tui_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func TestPublicLifecycle(t *testing.T) {
	r, e := tui.Load(tui.Demo())
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(120, 40)
	r.Draw(s, "")
	if e = r.Action("agent.text", map[string]any{"text": "hello"}); e != nil {
		t.Fatal(e)
	}
	if _, e = r.Snapshot(); e != nil {
		t.Fatal(e)
	}
	next, e := r.Reload(tui.Demo())
	if e != nil {
		t.Fatal(e)
	}
	next.Close()
	next.Close()
	if _, e = next.Reload(tui.Demo()); e == nil {
		t.Fatal("closed reload")
	}
}

func TestPublicPatchReplace(t *testing.T) {
	r, err := tui.Load(`return {view=ui.column{id='root',ui.text{id='label',text='old'}}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Patch("label", map[string]any{"text": "new"}); err != nil {
		t.Fatal(err)
	}
	if r.Node("label").Props["text"] != "new" {
		t.Fatal("patch not applied")
	}
	root, revision := rootNode(t, r), r.Revision()
	if err := r.Patch("label", map[string]any{"width": -1.0}); err == nil {
		t.Fatal("invalid patch accepted")
	}
	if !reflect.DeepEqual(rootNode(t, r), root) || r.Revision() != revision {
		t.Fatal("patch not atomic")
	}
	subtree := &tui.Node{Type: "input", ID: "editor", Props: map[string]any{"text": "hello"}}
	if err := r.Replace("label", subtree); err != nil {
		t.Fatal(err)
	}
	subtree.Props["text"] = "caller mutation"
	if r.Node("editor").Props["text"] != "hello" || r.Node("label") != nil {
		t.Fatal("replacement not cloned")
	}
	root, revision = rootNode(t, r), r.Revision()
	for _, bad := range []*tui.Node{nil, {Type: "box", ID: "bad", Children: []*tui.Node{nil}}} {
		if err := r.Replace("editor", bad); err == nil {
			t.Fatal("invalid replacement accepted")
		}
		if !reflect.DeepEqual(rootNode(t, r), root) || r.Revision() != revision {
			t.Fatal("replace not atomic")
		}
	}
	cycle := &tui.Node{Type: "box", ID: "cycle"}
	cycle.Children = []*tui.Node{cycle}
	if err := r.Replace("editor", cycle); err == nil {
		t.Fatal("cyclic replacement accepted")
	}
	r.Close()
	if err := r.Patch("editor", nil); err == nil {
		t.Fatal("closed patch")
	}
	if err := r.Replace("editor", subtree); err == nil {
		t.Fatal("closed replace")
	}
}

func TestOperationValidationContext(t *testing.T) {
	r, err := tui.Load(`return {view=ui.column{id='root',ui.text{id='first'},ui.button{id='target'}},actions={bad=function()ui.patch('first',{text='ok'});ui.patch('target',{align='middle'})end}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	check := func(err error, parts ...string) {
		t.Helper()
		if err == nil {
			t.Fatal("expected error")
		}
		for _, part := range parts {
			if !strings.Contains(err.Error(), part) {
				t.Fatalf("%q missing %q", err, part)
			}
		}
	}
	check(r.Action("bad", nil), "operations[2]", "target", "button", "property", "align")
	check(r.Replace("first", &tui.Node{Type: "text", ID: "target"}), "operations[1]", "duplicate id")
	packet := func(op string) []byte {
		return []byte(fmt.Sprintf(`{"revision":%d,"operations":[{"op":"patch","id":"first","props":{"text":"ok"}},%s]}`, r.Revision(), op))
	}
	check(r.ApplyJSON(packet(`{"op":"patch","id":"target","props":{"on_click":"missing"}}`)), "operations[2]", "target", "button", "on_click", "unknown action")
	check(r.ApplyJSON(packet(`{"op":"replace","id":"target","tree":{"type":"text","id":"replacement","props":{"width":false}}}`)), "operations[2]", "replacement", "text", "width")
	check(r.ApplyJSON(packet(`{"op":"replace","id":"target","tree":{"type":42}}`)), "operations[2].tree")
	check(r.ApplyJSON(packet(`{"op":"unknown","id":"target"}`)), "operations[2]", "unknown operation")
	if r.Node("first").Props["text"] != nil {
		t.Fatal("invalid operations committed")
	}
	if err := r.ApplyJSON([]byte(fmt.Sprintf(`{"revision":%d,"operations":[{"op":"replace","id":"target","tree":{"type":"button","id":"target","props":{"align":"middle"}}},{"op":"patch","id":"target","props":{"align":"center"}}]}`, r.Revision()))); err != nil {
		t.Fatal("final-tree validation regressed", err)
	}
}

func TestModalStagedFocusPreservesReturn(t *testing.T) {
	r, err := tui.Load(`return {view=ui.box{ui.input{id='first'},ui.input{id='second'},ui.overlay{id='modal',modal=true,hidden=true,ui.input{id='inside'},ui.input{id='other'}}},actions={open=function()ui.patch('modal',{hidden=false})end,focus=function()ui.focus('other')end,close=function()ui.patch('modal',{hidden=true})end}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	setFocus(t, r, "second")
	for _, action := range []string{"open", "focus", "close"} {
		if err := r.Action(action, nil); err != nil {
			t.Fatal(err)
		}
		r.ReconcileFocus()
	}
	if r.Focus() != "second" {
		t.Fatal("modal return focus", r.Focus())
	}
}

func TestTransactionalFocus(t *testing.T) {
	const source = `return {view=ui.column{id='root',ui.input{id='old'},ui.box{id='slot'}},actions={
 create=function()ui.replace('slot',ui.box{id='slot',ui.input{id='new'}});ui.focus('new')end,
 before=function()ui.focus('next');ui.replace('slot',ui.box{id='slot',ui.input{id='next'}})end,
 only=function()ui.focus('old')end,
 missing=function()ui.set('bad',true);host.dispatch('bad',{});ui.patch('old',{text='bad'});ui.focus('absent')end,
 disabled=function()ui.patch('old',{disabled=true});ui.focus('old')end,
 hidden=function()ui.replace('slot',ui.box{id='slot',hidden=true,ui.input{id='hidden'}});ui.focus('hidden')end,
 removed=function()ui.focus('old');ui.replace('old',ui.text{id='old'})end,
 fail=function()ui.focus('old');error('fail')end}}
 `
	r, err := tui.Load(source)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, tc := range []struct{ action, focus string }{{"create", "new"}, {"before", "next"}, {"only", "old"}, {"before", "next"}} {
		if err := r.Action(tc.action, nil); err != nil {
			t.Fatal(tc.action, err)
		}
		if r.Focus() != tc.focus {
			t.Fatal(tc.action, r.Focus())
		}
	}
	for _, action := range []string{"missing", "disabled", "hidden", "removed", "fail"} {
		root, revision, focus, events := rootNode(t, r), r.Revision(), r.Focus(), len(r.DrainEvents())
		if err := r.Action(action, nil); err == nil {
			t.Fatal("expected failure", action)
		}
		if !reflect.DeepEqual(rootNode(t, r), root) || r.Revision() != revision || r.Focus() != focus || len(r.DrainEvents()) != events || r.Model("bad") != nil {
			t.Fatal("rollback", action)
		}
		if err := r.Action("only", nil); err != nil || r.Focus() != "old" {
			t.Fatal("stale focus", err, r.Focus())
		}
	}
	if candidate, err := tui.Load(`ui.focus('initial');return {view=ui.input{id='initial'}}`); err == nil {
		candidate.Close()
		t.Fatal("initialization mutation accepted")
	}
}

func TestPatchAndReplaceAcceptGoInts(t *testing.T) {
	r, err := tui.Load(`return {view=ui.box{id='root',ui.box{id='child'}}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Patch("root", map[string]any{"width": 20, "height": int64(10), "padding": 1, "gap": 2}); err != nil {
		t.Fatalf("Patch rejected Go int/int64 numeric props: %v", err)
	}
	if err := r.Replace("child", &tui.Node{Type: "box", ID: "child", Props: map[string]any{"width": 5, "grow": 1}}); err != nil {
		t.Fatalf("Replace rejected Go int numeric props: %v", err)
	}
}

func TestTreeShapeLimitsBeforeClone(t *testing.T) {
	if mode := os.Getenv("LUGOTUI_TEST_CYCLE"); mode != "" {
		cycle := tui.Box().SetID("cycle")
		cycle.Children = append(cycle.Children, cycle)
		switch mode {
		case "loadview":
			if rt, err := tui.LoadView(cycle); err == nil {
				rt.Close()
				t.Fatal("LoadView accepted cyclic tree")
			}
		case "loadviewfunc":
			if rt, err := tui.LoadViewFunc(func(*tui.Runtime) *tui.Node { return cycle }); err == nil {
				rt.Close()
				t.Fatal("LoadViewFunc accepted cyclic tree")
			}
		case "reconcile":
			rt, err := tui.LoadView(tui.Text("ok").SetID("root"))
			if err != nil {
				t.Fatal(err)
			}
			defer rt.Close()
			if err := rt.ReconcileTree(cycle); err == nil {
				t.Fatal("ReconcileTree accepted cyclic tree")
			}
		default:
			t.Fatalf("unknown mode %q", mode)
		}
		return
	}

	for _, mode := range []string{"loadview", "loadviewfunc", "reconcile"} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestTreeShapeLimitsBeforeClone$")
		cmd.Env = append(os.Environ(), "LUGOTUI_TEST_CYCLE="+mode)
		out, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("%s cyclic tree failed (crashed/timed out): %v\n%s", mode, err, out)
		}
	}

	makeChain := func(depth int) *tui.Node {
		cur := tui.Text("leaf")
		for i := 0; i < depth; i++ {
			cur = tui.Box(cur)
		}
		return cur
	}
	if rt, err := tui.LoadView(makeChain(64)); err != nil {
		t.Fatalf("boundary depth 64 rejected: %v", err)
	} else {
		rt.Close()
	}
	if rt, err := tui.LoadView(makeChain(65)); err == nil {
		rt.Close()
		t.Fatal("depth 65 accepted")
	}

	dag := tui.Text("leaf")
	for i := 0; i < 14; i++ {
		dag = tui.Column(dag, dag)
	}
	if rt, err := tui.LoadView(dag); err == nil {
		rt.Close()
		t.Fatal("oversized DAG accepted")
	}
	if rt, err := tui.LoadViewFunc(func(*tui.Runtime) *tui.Node { return dag }); err == nil {
		rt.Close()
		t.Fatal("LoadViewFunc accepted oversized DAG")
	}

	rt, err := tui.LoadView(tui.Text("ok").SetID("base"))
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if err := rt.ReconcileTree(dag); err == nil {
		t.Fatal("ReconcileTree accepted oversized DAG")
	}
	if rt.Node("base") == nil {
		t.Fatal("failed ReconcileTree corrupted existing tree")
	}

	shared := tui.Text("shared")
	smallDAG := tui.Column(shared, shared).SetID("dag_root")
	rtDAG, err := tui.LoadView(smallDAG)
	if err != nil {
		t.Fatalf("valid small DAG rejected: %v", err)
	}
	defer rtDAG.Close()
	root := rtDAG.Node("dag_root")
	if root == nil || len(root.Children) != 2 || root.Children[0].ID == root.Children[1].ID {
		t.Fatalf("valid small DAG not expanded cleanly: %+v", root)
	}
}

func TestActionRollbackRestoresMutatedWidgetState(t *testing.T) {
	var actErr error
	var observerCalls int
	rt, err := tui.LoadView(
		tui.Column(
			tui.NewNode("input").SetID("other"),
			tui.Input("bound_key").SetID("bound_inp"),
			tui.Button("Go").SetID("btn").OnClick("fail_paste"),
		).SetID("root"),
		tui.WithState("bound_key", "seed"),
		tui.WithStateObserver(func(string, any, any) {
			observerCalls++
		}),
		tui.WithAction("fail_paste", func(r *tui.Runtime, _ any) error {
			if err := r.SetFocus("other"); err != nil {
				return err
			}
			if err := r.Paste("EXTRA"); err != nil {
				return err
			}
			if err := r.SetFocus("bound_inp"); err != nil {
				return err
			}
			if err := r.Paste("MUT"); err != nil {
				return err
			}
			return actErr
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	if err := rt.SetFocus("other"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Paste("init"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Key(tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModShift)); err != nil {
		t.Fatal(err)
	}
	if err := rt.SetFocus("btn"); err != nil {
		t.Fatal(err)
	}
	before := rt.State("other")
	beforeBound := rt.State("bound_inp")
	revBefore := rt.Revision()
	focusBefore := rt.Focus()
	observerCalls = 0
	actErr = errors.New("boom")

	if err := rt.Action("fail_paste", nil); err == nil {
		t.Fatal("expected action error")
	}
	after := rt.State("other")
	afterBound := rt.State("bound_inp")
	if !reflect.DeepEqual(after, before) || !reflect.DeepEqual(afterBound, beforeBound) || rt.String("bound_key") != "seed" || rt.Revision() != revBefore || rt.Focus() != focusBefore || observerCalls != 0 {
		t.Fatalf("Action rollback leaked WidgetState mutation: after=%+v before=%+v bound=%+v/%+v model=%q rev=%d/%d focus=%q/%q observers=%d",
			after, before, afterBound, beforeBound, rt.String("bound_key"), rt.Revision(), revBefore, rt.Focus(), focusBefore, observerCalls)
	}
}

func TestCollectionPayloadMutationIsolatedFromModelAndTree(t *testing.T) {
	mutatePayload := func(payload any, fail bool) error {
		p, _ := payload.(map[string]any)
		val, _ := p["value"].(map[string]any)
		if val != nil {
			val["text"] = "hacked"
			if children, ok := val["children"].([]any); ok && len(children) > 0 {
				if child, ok := children[0].(map[string]any); ok {
					child["text"] = "dirty_child"
				}
			}
		}
		if fail {
			return errors.New("reject")
		}
		return nil
	}

	rt, err := tui.LoadView(
		tui.Column(
			tui.List().SetID("filt_list").Source("items").Filterable(true).OnSelect("sel_fail").OnChange("chg_fail"),
			tui.List().SetID("plain_list").Prop("items", []any{
				map[string]any{"text": "static", "description": "clean"},
			}).OnSelect("sel_ok"),
			tui.Tree().SetID("tree_widget").Source("nodes").OnSelect("sel_fail"),
		).SetID("root"),
		tui.WithState("items", []any{
			map[string]any{"text": "first", "description": "clean"},
			map[string]any{"text": "second", "description": "clean"},
		}),
		tui.WithState("nodes", []any{
			map[string]any{
				"id":   "n1",
				"text": "parent",
				"children": []any{
					map[string]any{"id": "n1a", "text": "clean_child"},
				},
			},
		}),
		tui.WithAction("sel_fail", func(_ *tui.Runtime, p any) error { return mutatePayload(p, true) }),
		tui.WithAction("chg_fail", func(_ *tui.Runtime, p any) error { return mutatePayload(p, true) }),
		tui.WithAction("sel_ok", func(_ *tui.Runtime, p any) error { return mutatePayload(p, false) }),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	checkItemsClean := func(ctx string) {
		t.Helper()
		raw, _ := rt.Model("items").([]any)
		for i, item := range raw {
			m := item.(map[string]any)
			if m["text"] == "hacked" {
				t.Fatalf("%s: model item %d mutated via payload: %+v", ctx, i, m)
			}
		}
	}

	if err := rt.SetFocus("filt_list"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err == nil {
		t.Fatal("expected on_select error")
	}
	checkItemsClean("after failed on_select")

	if err := rt.Key(tcell.NewEventKey(tcell.KeyDown, 0, 0)); err == nil {
		t.Fatal("expected on_change error")
	}
	checkItemsClean("after failed on_change")

	if err := rt.SetFocus("tree_widget"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err == nil {
		t.Fatal("expected tree on_select error")
	}
	nodes := rt.Model("nodes").([]any)
	n1 := nodes[0].(map[string]any)
	child := n1["children"].([]any)[0].(map[string]any)
	if n1["text"] != "parent" || child["text"] != "clean_child" {
		t.Fatalf("tree model mutated via payload: %+v", n1)
	}

	if err := rt.SetFocus("plain_list"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err != nil {
		t.Fatalf("plain_list on_select failed: %v", err)
	}
	staticItems := rt.Node("plain_list").Props["items"].([]any)
	staticItem := staticItems[0].(map[string]any)
	if staticItem["text"] != "static" || staticItem["description"] != "clean" {
		t.Fatalf("static node item mutated via payload: %+v", staticItem)
	}
}

func TestHostEventQueueLimitEnforcedAcrossActionAndEmit(t *testing.T) {
	noop := tui.WithOnEvent(func(*tui.Runtime, tui.HostEvent) error { return nil })

	rtAction, err := tui.LoadView(tui.Text("ok").SetID("root"), noop)
	if err != nil {
		t.Fatal(err)
	}
	defer rtAction.Close()

	for i := 0; i < 256; i++ {
		if err := rtAction.Action("host.ev", map[string]any{"i": i}); err != nil {
			t.Fatalf("action %d failed: %v", i, err)
		}
	}
	if err := rtAction.Action("host.ev", map[string]any{"i": 256}); err == nil {
		t.Fatal("257th fallback Action bypassed 256 host event limit")
	}
	if got := len(rtAction.DrainEvents()); got != 256 {
		t.Fatalf("drained %d events, want 256", got)
	}
	if err := rtAction.Action("host.after", nil); err != nil {
		t.Fatalf("action after drain failed: %v", err)
	}
	if got := len(rtAction.DrainEvents()); got != 1 {
		t.Fatalf("expected 1 event after drain, got %d", got)
	}

	rtEmit, err := tui.LoadView(tui.Text("ok").SetID("root"), noop)
	if err != nil {
		t.Fatal(err)
	}
	defer rtEmit.Close()

	for i := 0; i < 260; i++ {
		rtEmit.Emit("emit.ev", map[string]any{"i": i})
	}
	if err := rtEmit.Action("host.after_emit", nil); err == nil {
		t.Fatal("fallback Action accepted event when Emit filled queue")
	}
	if got := len(rtEmit.DrainEvents()); got != 256 {
		t.Fatalf("Emit bypassed 256 host event limit: got %d events", got)
	}
	rtEmit.Emit("emit.after_drain", nil)
	if got := rtEmit.DrainEvents(); len(got) != 1 || got[0].Action != "emit.after_drain" {
		t.Fatalf("Emit after drain unexpected: %+v", got)
	}
}

func TestLowLevelReloadProducesIndependentCandidate(t *testing.T) {
	oldRet, err := tui.LoadView(
		tui.Column(tui.Input("val").SetID("inp")).SetID("root"),
		tui.WithState("val", "hello"),
		tui.WithState("n", 1),
		tui.WithAction("inc", func(rt *tui.Runtime, _ any) error {
			return rt.AddInt("n", 1)
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := oldRet.SetFocus("inp"); err != nil {
		t.Fatal(err)
	}
	nextRet, err := oldRet.Reload("")
	if err != nil {
		t.Fatal(err)
	}
	if err := nextRet.Set("isolated", "yes"); err != nil {
		t.Fatal(err)
	}
	if oldRet.String("isolated") != "" {
		t.Fatal("nextRet.Set mutated oldRet model")
	}
	oldRet.Close()
	if nextRet.State("inp").Value != "hello" || nextRet.Focus() != "inp" {
		t.Fatalf("retained Reload lost state/focus: val=%q focus=%q", nextRet.State("inp").Value, nextRet.Focus())
	}
	if err := nextRet.Set("k", 2); err != nil {
		t.Fatalf("nextRet.Set failed after oldRet.Close(): %v", err)
	}
	if err := nextRet.Action("inc", nil); err != nil || nextRet.Int("n") != 2 {
		t.Fatalf("nextRet.Action failed after oldRet.Close(): err=%v n=%d", err, nextRet.Int("n"))
	}
	nextRet2, err := nextRet.ReloadNamed("", "<retained>")
	if err != nil {
		t.Fatal(err)
	}
	nextRet.Close()
	if err := nextRet2.Set("k", 3); err != nil {
		t.Fatalf("nextRet2.Set failed after nextRet.Close(): %v", err)
	}
	nextRet2.Close()

	failView := false
	oldReact, err := tui.LoadViewFunc(
		func(rt *tui.Runtime) *tui.Node {
			if failView {
				return nil
			}
			return tui.Column(
				tui.Input("val").SetID("inp"),
				tui.Textf("n=%d", rt.Int("n")).SetID("lbl"),
			).SetID("root")
		},
		tui.WithState("val", "abc"),
		tui.WithState("n", 10),
		tui.WithAction("inc", func(rt *tui.Runtime, _ any) error {
			return rt.AddInt("n", 1)
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	failView = true
	if _, err := oldReact.Reload(""); err == nil {
		t.Fatal("expected failed ViewFunc reload to error")
	}
	failView = false
	if err := oldReact.Set("n", 11); err != nil {
		t.Fatalf("oldReact unusable after failed reload: %v", err)
	}
	nextReact, err := oldReact.Reload("")
	if err != nil {
		t.Fatal(err)
	}
	oldReact.Close()
	if nextReact.State("inp").Value != "abc" || nextReact.Int("n") != 11 {
		t.Fatalf("reactive Reload lost state: inp=%q n=%d", nextReact.State("inp").Value, nextReact.Int("n"))
	}
	if err := nextReact.Set("n", 42); err != nil {
		t.Fatalf("nextReact.Set failed after oldReact.Close(): %v", err)
	}
	if err := nextReact.Action("inc", nil); err != nil || nextReact.Int("n") != 43 {
		t.Fatalf("nextReact.Action failed after oldReact.Close(): err=%v n=%d", err, nextReact.Int("n"))
	}
	nextReact.Close()
}

func TestRuntimeOnUsesReloadedRuntime(t *testing.T) {
	src1 := `local ui=require('ui'); return {view=ui.text{id='lbl',text='v1'}}`
	src2 := `local ui=require('ui'); return {view=ui.text{id='lbl',text='v2'}}`
	old, err := tui.Load(src1)
	if err != nil {
		t.Fatal(err)
	}
	old.On("increment", func(rt *tui.Runtime, _ any) error {
		return rt.AddInt("count", 1)
	})

	next1, err := old.Reload(src2)
	if err != nil {
		t.Fatal(err)
	}
	old.Close()

	if err := next1.Action("increment", nil); err != nil {
		t.Fatalf("increment after Reload failed: %v", err)
	}
	if got := next1.Int("count"); got != 1 {
		t.Fatalf("expected count=1 on next1, got %d", got)
	}

	next2, err := next1.ReloadNamed(src1, "<v3>")
	if err != nil {
		t.Fatal(err)
	}
	next1.Close()

	if _, err := next2.Reload("while true do end"); err == nil {
		t.Fatal("expected bad reload to fail")
	}
	if err := next2.Action("increment", nil); err != nil {
		t.Fatalf("increment after ReloadNamed/failed reload failed: %v", err)
	}
	if got := next2.Int("count"); got != 2 {
		t.Fatalf("expected count=2 on next2, got %d", got)
	}
	next2.Close()
}

func TestManualLayoutUpdatesDrawCacheAndSnapshot(t *testing.T) {
	makeRT := func() *tui.Runtime {
		rt, err := tui.LoadView(tui.Row(
			tui.Text("LEFT").Grow(1).SetID("a"),
			tui.Text("RIGHT").Grow(1).SetID("b"),
		).SetID("root"))
		if err != nil {
			t.Fatal(err)
		}
		return rt
	}
	r1 := makeRT()
	defer r1.Close()
	r2 := makeRT()
	defer r2.Close()

	s1 := tcell.NewSimulationScreen("UTF-8")
	if err := s1.Init(); err != nil {
		t.Fatal(err)
	}
	defer s1.Fini()
	s1.SetSize(80, 20)

	s2 := tcell.NewSimulationScreen("UTF-8")
	if err := s2.Init(); err != nil {
		t.Fatal(err)
	}
	defer s2.Fini()
	s2.SetSize(80, 20)

	r1.Draw(s1, "")
	if err := r1.Layout(10, 5); err != nil {
		t.Fatal(err)
	}
	r1.Draw(s1, "")
	r2.Draw(s2, "")

	if got, want := r1.Node("b").Rect, r2.Node("b").Rect; got != want {
		t.Fatalf("Draw after manual Layout used stale bounds: got %+v, want %+v", got, want)
	}
	c1, _, _, _ := s1.GetContent(40, 0)
	c2, _, _, _ := s2.GetContent(40, 0)
	if c1 != c2 || c1 != 'R' {
		t.Fatalf("Draw after manual Layout rendered stale positions: got %q, want %q ('R')", c1, c2)
	}

	r3 := makeRT()
	defer r3.Close()
	if err := r3.Layout(20, 6); err != nil {
		t.Fatal(err)
	}
	snapBytes, err := r3.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	var snap struct {
		LayoutValid bool
		Nodes       []struct {
			ID     string
			Bounds tui.Rect
		}
	}
	if err := json.Unmarshal(snapBytes, &snap); err != nil {
		t.Fatal(err)
	}
	if !snap.LayoutValid {
		t.Fatal("expected Snapshot LayoutValid=true after manual Layout")
	}
	for _, n := range snap.Nodes {
		if n.ID == "b" && n.Bounds.W != 10 {
			t.Fatalf("expected Snapshot bounds W=10 after Layout(20, 6), got %+v", n.Bounds)
		}
	}
}
