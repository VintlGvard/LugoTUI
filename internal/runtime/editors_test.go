package runtime

import (
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/gdamore/tcell/v2"
)

func TestEditorRebindIsolatesSensitiveValueAndHistory(t *testing.T) {
	for _, mode := range []string{"password", "none"} {
		for _, path := range []string{"replace", "patch", "unbind", "reconcile", "reveal"} {
			t.Run(mode+"/"+path, func(t *testing.T) {
				data := map[string]any{"secret": "private", "public": "visible"}
				r, err := LoadNode(widgets.Input("secret").SetID("edit").Echo(mode), data, nil, false)
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				if err := r.Paste("x"); err != nil {
					t.Fatal(err)
				}
				if len(r.State["edit"].Undo) == 0 {
					t.Fatal("expected an edit in history")
				}
				want := ""
				switch path {
				case "replace":
					err = r.Replace("edit", widgets.Input("missing").SetID("edit"))
				case "patch":
					want = "visible"
					err = r.Patch("edit", map[string]any{"bind": "public", "echo": "normal"})
				case "unbind":
					err = r.Replace("edit", widgets.Input("").SetID("edit"))
				case "reconcile":
					err = r.ReconcileTree(widgets.Input("missing").SetID("edit"))
				case "reveal":
					want = r.String("secret")
					err = r.Patch("edit", map[string]any{"echo": "normal"})
				}
				if err != nil {
					t.Fatal(err)
				}
				s := r.State["edit"]
				if s.Value != want || r.String("missing") != "" || r.String("public") != "visible" {
					t.Fatal("editor value crossed binding boundary")
				}
				if (len(s.Undo)+len(s.Redo) > 0) != (path == "reveal") {
					t.Fatal("history did not follow binding identity")
				}
			})
		}
	}
}

func TestTextareaAltEnterRespectsLimit(t *testing.T) {
	r, err := Load(`return {view=ui.textarea{id='edit',text='x',char_limit=1}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	event := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModAlt)
	if err := r.Key(event); err != nil {
		t.Fatal(err)
	}
	if got := r.State["edit"].Value; got != "x" {
		t.Fatalf("Alt+Enter bypassed char_limit: %q", got)
	}
	if err := r.Patch("edit", map[string]any{"char_limit": 0.0}); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(event); err != nil {
		t.Fatal(err)
	}
	if got := r.State["edit"].Value; !strings.Contains(got, "\n") {
		t.Fatalf("Alt+Enter did not insert newline: %q", got)
	}
}

func TestEditorConfiguration(t *testing.T) {
	for _, props := range []map[string]any{
		{"echo": "secret"}, {"echo_character": ""}, {"echo_character": "ab"}, {"echo_character": "\n"},
		{"char_limit": -1.0}, {"char_limit": 1.5}, {"char_limit": "3"}, {"validation_pattern": "["},
		{"suggestions": []any{"ok", false}}, {"suggestions": []string{"two\nlines"}}, {"line_numbers": "yes"},
	} {
		if err := editors.Validate(&widgets.Node{Type: "input", Props: props}); err == nil {
			t.Errorf("accepted invalid props: %v", props)
		}
	}
	for _, props := range []map[string]any{
		{"suggestions": make([]string, core.MaxNodes+1)},
		{"suggestions": []string{strings.Repeat("x", core.MaxText+1)}},
	} {
		if err := editors.Validate(&widgets.Node{Type: "input", Props: props}); err == nil {
			t.Errorf("unbounded suggestions accepted")
		}
	}
	if err := editors.Validate(&widgets.Node{Type: "text", Props: map[string]any{"char_limit": "x"}}); err == nil {
		t.Fatal("editor property accepted on text node")
	}
	if err := editors.Validate(&widgets.Node{Type: "textarea", Props: map[string]any{"echo": "password", "echo_character": "🔒", "char_limit": 3.0, "suggestions": []string{"valid"}, "validation_pattern": "^[a-z]+$", "line_numbers": true}}); err != nil {
		t.Fatal(err)
	}
}

func TestEditorInsertGraphemeLimitsAndUndo(t *testing.T) {
	n := &widgets.Node{Type: "input", Props: map[string]any{"char_limit": 3.0}}
	s := &state.WidgetState{Value: "a👩‍💻b", Cursor: 2, Anchor: 1}
	changed, err := editors.Insert(n, s, "éxy")
	if err != nil || !changed || s.Value != "aéb" || s.Cursor != 2 || s.Anchor != -1 || len(s.Undo) != 1 || s.Undo[0] != "a👩‍💻b" {
		t.Fatalf("replacement: %+v, %v", s, err)
	}
	changed, err = editors.Insert(n, s, "z")
	if err != nil || changed || len(s.Undo) != 1 {
		t.Fatalf("full limit changes undo: %+v %v", s, err)
	}
	n.Props["char_limit"] = 0.0
	s.Value = strings.Repeat("x", core.MaxText)
	s.Cursor = core.MaxText
	s.Anchor = core.MaxText - 1
	changed, err = editors.Insert(n, s, "y")
	if err != nil || !changed || len(s.Value) != core.MaxText {
		t.Fatalf("exact byte replacement: changed %v, %v", changed, err)
	}
	before := s.Value
	changed, err = editors.Insert(n, s, "é")
	if err != editors.ErrInputLimit || changed || s.Value != before {
		t.Fatalf("byte limit not atomic: %v %v", changed, err)
	}
}

func TestEditorCombiningMarkAtLimit(t *testing.T) {
	n := &widgets.Node{Type: "input", Props: map[string]any{"char_limit": 1.0}}
	s := &state.WidgetState{Value: "e", Cursor: 1, Anchor: -1}
	changed, err := editors.Insert(n, s, "\u0301")
	if err != nil || !changed || s.Value != "e\u0301" || s.Cursor != 1 {
		t.Fatalf("combining mark: %+v, %v", s, err)
	}
}

func TestEditorEchoAndSuggestions(t *testing.T) {
	n := &widgets.Node{Type: "input", Props: map[string]any{"suggestions": []any{"hello", "help", "helm"}}}
	s := &state.WidgetState{Value: "hel", Cursor: 3, Anchor: -1}
	if got := editors.Suggestion(n, s); got != "lo" {
		t.Fatalf("suggestion %q", got)
	}
	s.Selected = 1
	if got := editors.Suggestion(n, s); got != "p" {
		t.Fatalf("cycled suggestion %q", got)
	}
	s.Cursor = 1
	if got := editors.Suggestion(n, s); got != "" {
		t.Fatalf("suggestion away from end %q", got)
	}
	s.Value = "👩‍💻é"
	n.Props["echo"] = "password"
	if got := editors.Display(n, s); got != "**" {
		t.Fatalf("mask %q", got)
	}
	if got := editors.Suggestion(n, s); got != "" {
		t.Fatalf("secret completion leaked %q", got)
	}
	n.Props["echo"] = "none"
	if got := editors.Display(n, s); got != "" {
		t.Fatalf("hidden echo %q", got)
	}
	if got := len(editors.Graphemes(n, s)); got != 2 {
		t.Fatalf("hidden editor lost indices: %d", got)
	}
	s.Value = ""
	n.Props["placeholder"] = "secret"
	if got := editors.Display(n, s); got != "secret" {
		t.Fatalf("placeholder %q", got)
	}
}

func TestEditorValidationRetainsInvalidValue(t *testing.T) {
	n := &widgets.Node{Type: "input", Props: map[string]any{"validation_pattern": "^[0-9]+$", "validation_error": "digits required"}}
	s := &state.WidgetState{Anchor: -1}
	if changed, err := editors.Insert(n, s, "bad"); !changed || err != nil {
		t.Fatalf("invalid user input rejected: %v %v", changed, err)
	}
	if s.Value != "bad" || editors.Validation(n, s.Value) != "digits required" {
		t.Fatalf("validation: %+v", s)
	}
	if got := editors.Validation(n, "123"); got != "" {
		t.Fatalf("valid input: %q", got)
	}
}

func TestEditorWordMovementAndSelection(t *testing.T) {
	n := &widgets.Node{Type: "textarea", ID: "edit", Props: map[string]any{}}
	s := &state.WidgetState{Value: "one  👩‍💻two\nthree", Cursor: 15, Anchor: -1}
	s.Cursor = len(utext.Graphemes(s.Value))
	r := &Runtime{State: map[string]*state.WidgetState{"edit": s}}
	for _, tc := range []struct {
		key    tcell.Key
		mod    tcell.ModMask
		cursor int
		anchor int
	}{
		{tcell.KeyLeft, tcell.ModCtrl, 10, -1},
		{tcell.KeyLeft, tcell.ModCtrl | tcell.ModShift, 5, 10},
		{tcell.KeyRight, tcell.ModAlt, 9, -1},
		{tcell.KeyHome, tcell.ModCtrl, 0, -1},
	} {
		handled, err := editors.HandleKey(r.widgetContext(), n, tcell.NewEventKey(tc.key, 0, tc.mod))
		if err != nil || !handled || s.Cursor != tc.cursor || s.Anchor != tc.anchor {
			t.Fatalf("%v: cursor=%d anchor=%d handled=%v err=%v", tc.key, s.Cursor, s.Anchor, handled, err)
		}
	}
}

func TestEditorKeyKillsCompletionAndUndo(t *testing.T) {
	r, err := Load(`local ui=require('ui'); return {view=ui.input{id='edit'},actions={}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	n := r.Nodes["edit"]
	s := r.State["edit"]
	s.Value = "one two three"
	s.Cursor = 7
	s.Anchor = -1
	for _, tc := range []struct {
		key    tcell.Key
		rune   rune
		mod    tcell.ModMask
		want   string
		cursor int
	}{
		{tcell.KeyCtrlW, 0, 0, "one  three", 4},
		{tcell.KeyCtrlK, 0, 0, "one ", 4},
		{tcell.KeyCtrlU, 0, 0, "", 0},
	} {
		handled, err := editors.HandleKey(r.widgetContext(), n, tcell.NewEventKey(tc.key, tc.rune, tc.mod))
		if err != nil || !handled || s.Value != tc.want || s.Cursor != tc.cursor {
			t.Fatalf("%v: value=%q cursor=%d err=%v", tc.key, s.Value, s.Cursor, err)
		}
	}
	if len(s.Undo) != 3 {
		t.Fatalf("kills did not save undo: %+v", s.Undo)
	}
	s.Value = "hel"
	s.Cursor = 3
	s.Anchor = -1
	n.Props["suggestions"] = []string{"hello", "help"}
	if handled, err := editors.HandleKey(r.widgetContext(), n, tcell.NewEventKey(tcell.KeyCtrlN, 0, 0)); !handled || err != nil || editors.Suggestion(n, s) != "p" {
		t.Fatalf("cycle: %v %v", handled, err)
	}
	if handled, err := editors.HandleKey(r.widgetContext(), n, tcell.NewEventKey(tcell.KeyTab, 0, 0)); !handled || err != nil || s.Value != "help" {
		t.Fatalf("accept: %q %v %v", s.Value, handled, err)
	}
	if handled, err := editors.HandleKey(r.widgetContext(), n, tcell.NewEventKey(tcell.KeyTab, 0, 0)); handled || err != nil {
		t.Fatalf("tab should focus after completion: %v %v", handled, err)
	}
}

func TestEditorRuntimeCallbacksPasteAndUndo(t *testing.T) {
	r, err := Load(`local ui=require('ui'); return {view=ui.input{id='edit',char_limit=3,validation_pattern='^[0-9]+$',on_change='changed',on_submit='submitted'},actions={changed=function(e) ui.set('error',e.error); ui.set('value',e.value) end,submitted=function(e) ui.set('submit_error',e.error) end}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Paste("abxyz"); err != nil {
		t.Fatal(err)
	}
	s := r.State["edit"]
	if s.Value != "abx" || r.Data["error"] != "value does not match validation_pattern" || r.Data["value"] != "abx" {
		t.Fatalf("paste callback: %+v %+v", s, r.Data)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if r.Data["submit_error"] != "value does not match validation_pattern" {
		t.Fatalf("submit validation missing: %+v", r.Data)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlZ, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if s.Value != "" {
		t.Fatalf("undo paste: %q", s.Value)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlY, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if s.Value != "abx" {
		t.Fatalf("redo paste: %q", s.Value)
	}
}

func TestEditorRuntimeMaskedRendering(t *testing.T) {
	r, err := Load(`local ui=require('ui'); return {view=ui.input{id='edit',width=20,height=1,prompt='> ',echo='password',text='secret'}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(20, 2)
	r.Draw(screen, "")
	var visible strings.Builder
	for x := 0; x < 20; x++ {
		c, _, _, _ := screen.GetContent(x, 0)
		visible.WriteRune(c)
	}
	if !strings.HasPrefix(visible.String(), "> ******") || strings.Contains(visible.String(), "secret") {
		t.Fatalf("mask render: %q", visible.String())
	}
}

func TestEditorPrefixAndMaskedPositions(t *testing.T) {
	n := &widgets.Node{Type: "textarea", Rect: core.Rect{W: 20, H: 3}, Props: map[string]any{"prompt": "> ", "line_numbers": true, "echo": "password"}}
	s := &state.WidgetState{Value: "界\nsecond"}
	if got := editors.LinePrefix(n, s.Value, 2); got != "> 2 " {
		t.Fatalf("line prefix %q", got)
	}
	if got := editors.LinePrefix(n, s.Value, 0); got != ">   " {
		t.Fatalf("wrap prefix %q", got)
	}
	cr := editors.Rect(n, s)
	if cr.X != 4 || cr.W != 16 {
		t.Fatalf("editor rect %+v", cr)
	}
	g, p := editors.Index(n, s, 16)
	if len(g) != 8 || g[1] != "\n" || p[1] != [2]int{1, 0} || p[2] != [2]int{0, 1} {
		t.Fatalf("mask positions %q %v", g, p)
	}
}

func TestLuaTransactionRollsBackClosureUpvalues(t *testing.T) {
	src := `
local ui = require('ui')
local count = 10
local stats = { n = 1, nested = { tag = 'ok' } }
local function bumpHidden(delta)
	count = count + delta
	stats.n = stats.n + delta
	stats.nested.tag = 'dirty'
end
return {
	view = ui.text{ id = 't', text = 'ok' },
	actions = {
		fail = function()
			bumpHidden(5)
			ui.set('model_val', 'mutated')
			error('boom')
		end,
		read = function()
			ui.set('count', count)
			ui.set('stats_n', stats.n)
			ui.set('tag', stats.nested.tag)
		end,
	},
}
`
	r, err := Load(src)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.Action("fail", nil); err == nil {
		t.Fatal("expected fail action error")
	}
	if r.Data["model_val"] != nil {
		t.Fatalf("model_val leaked after rollback: %v", r.Data["model_val"])
	}
	if err := r.Action("read", nil); err != nil {
		t.Fatal(err)
	}
	if r.Data["count"] != float64(10) || r.Data["stats_n"] != float64(1) || r.Data["tag"] != "ok" {
		t.Fatalf("upvalues were not rolled back: count=%v stats_n=%v tag=%v", r.Data["count"], r.Data["stats_n"], r.Data["tag"])
	}
}

func TestLuaTransactionRollsBackDeepTablesKeysAndUpvalues(t *testing.T) {
	src := `
local ui = require('ui')
local function makeChain(depth, leaf)
	local cur = { val = leaf }
	for i = 1, depth do
		cur = { next = cur }
	end
	return cur
end
local function readLeaf(root, depth)
	local cur = root
	for i = 1, depth do
		cur = cur.next
	end
	return cur
end

gchain = makeChain(20, 'clean')
local lchain = makeChain(20, 'clean')
local deepChain = makeChain(100, 'deep')
local sharedLeaf = { tag = 'same' }
gshared = makeChain(18, sharedLeaf)
local lshared = makeChain(18, sharedLeaf)

local secret = 'ok'
local function bumpSecret() secret = 'dirty' end
local function readSecret() return secret end
local hiddenHolder = makeChain(20, { bump = bumpSecret, read = readSecret })
local keyTbl = { tag = 'clean' }
local dict = { [keyTbl] = 'entry' }
local cyc = { v = 'ok' }
cyc.self = cyc

return {
	view = ui.text{ id = 't', text = 'ok' },
	actions = {
		fail = function()
			readLeaf(gchain, 20).val = 'dirty'
			readLeaf(lchain, 20).val = 'dirty'
			readLeaf(deepChain, 100).val = 'dirty'
			readLeaf(gshared, 18).val.tag = 'mutated'
			readLeaf(hiddenHolder, 20).val.bump()
			keyTbl.tag = 'dirty'
			cyc.self.v = 'dirty'
			error('boom')
		end,
		read = function()
			ui.set('deep_global', readLeaf(gchain, 20).val)
			ui.set('deep_local', readLeaf(lchain, 20).val)
			ui.set('deep_100', readLeaf(deepChain, 100).val)
			ui.set('alias_same', readLeaf(gshared, 18).val == readLeaf(lshared, 18).val)
			ui.set('alias_tag', readLeaf(lshared, 18).val.tag)
			ui.set('deep_upval', readLeaf(hiddenHolder, 20).val.read())
			local keyTag = ''
			for k, _ in pairs(dict) do
				keyTag = k.tag
			end
			ui.set('key_tag', keyTag)
			ui.set('cyc_v', cyc.self.v)
		end,
	},
}
`
	r, err := Load(src)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.Action("fail", nil); err == nil {
		t.Fatal("expected fail action error")
	}
	if err := r.Action("read", nil); err != nil {
		t.Fatal(err)
	}
	if r.Data["deep_global"] != "clean" || r.Data["deep_local"] != "clean" || r.Data["deep_100"] != "deep" || r.Data["alias_same"] != true || r.Data["alias_tag"] != "same" || r.Data["deep_upval"] != "ok" || r.Data["key_tag"] != "clean" || r.Data["cyc_v"] != "ok" {
		t.Fatalf("deep lua rollback leaked: %+v", r.Data)
	}
}

func TestFocusedEditorConsumesTypingBeforeGlobalKeymap(t *testing.T) {
	src := `
local ui = require('ui')
return {
	keymap = { q = 'quit_act', j = 'down_act', ['?'] = 'help_act', Backspace = 'back_act', F1 = 'f1_act', ['Ctrl+P'] = 'palette_act' },
	view = ui.column{
		ui.input{ id = 'inp', text = '' },
		ui.help{ id = 'hlp', keys = { { keys = { '?' }, action = 'binding_act', label = 'help' } } },
	},
	actions = {
		quit_act = function() host.dispatch('quit_act', {}) end,
		down_act = function() host.dispatch('down_act', {}) end,
		help_act = function() host.dispatch('help_act', {}) end,
		back_act = function() host.dispatch('back_act', {}) end,
		f1_act = function() host.dispatch('f1_act', {}) end,
		palette_act = function() host.dispatch('palette_act', {}) end,
		binding_act = function() host.dispatch('binding_act', {}) end,
	},
}
`
	r, err := Load(src)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	for _, ch := range []rune{'q', 'j', '?'} {
		if err := r.Key(tcell.NewEventKey(tcell.KeyRune, ch, tcell.ModNone)); err != nil {
			t.Fatal(err)
		}
	}
	if ev := r.DrainEvents(); len(ev) != 0 {
		t.Fatalf("editor keys leaked to global keymap/bindingKey: %+v", ev)
	}
	if got := r.State["inp"].Value; got != "qj?" {
		t.Fatalf("expected input value %q, got %q", "qj?", got)
	}

	if err := r.Key(tcell.NewEventKey(tcell.KeyBackspace2, 0, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if ev := r.DrainEvents(); len(ev) != 0 {
		t.Fatalf("backspace leaked to global keymap: %+v", ev)
	}
	if got := r.State["inp"].Value; got != "qj" {
		t.Fatalf("expected input value %q after backspace, got %q", "qj", got)
	}

	if err := r.Key(tcell.NewEventKey(tcell.KeyF1, 0, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlP, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	ev := r.DrainEvents()
	if len(ev) != 2 || ev[0].Action != "f1_act" || ev[1].Action != "palette_act" {
		t.Fatalf("expected non-editor global hotkeys to still fire, got %+v", ev)
	}
}

func TestActionRollbackPreservesQueuedEventAndRejectsNested(t *testing.T) {
	const src = `
local ui = require("ui")
return {
	view = ui.text{ id = "t", text = "ok" },
	actions = {
		enqueue = function()
			host.dispatch("evt", { v = "initial" })
		end,
		fail_replace = function()
			host.dispatch("evt", { v = "corrupted" }, true)
			error("boom")
		end,
	},
}
`
	r, err := LoadWithConfig(src, "", map[string]any{"cfg": map[string]any{"k": "v"}}, map[string]GoActionFunc{
		"nested": func(rt *Runtime, _ map[string]any) error {
			return rt.Action("enqueue", nil)
		},
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.Action("enqueue", nil); err != nil {
		t.Fatal(err)
	}
	if err := r.Action("fail_replace", nil); err == nil {
		t.Fatal("expected fail_replace to fail")
	}
	ev := r.DrainEvents()
	if len(ev) != 1 {
		t.Fatalf("expected 1 event after rollback, got %d", len(ev))
	}
	payload, _ := ev[0].Payload.(map[string]any)
	if payload["v"] != "initial" {
		t.Fatalf("expected initial payload after rollback, got %#v", ev[0].Payload)
	}

	if err := r.Action("nested", nil); err == nil {
		t.Fatal("expected nested action to fail")
	}
}

func TestStateObserverDetachedAndNoFalseNotification(t *testing.T) {
	r, err := LoadNode(widgets.Text("ok").SetID("t"), map[string]any{
		"cfg":   map[string]any{"k": "v"},
		"other": 1,
	}, map[string]GoActionFunc{
		"touch_other": func(rt *Runtime, _ map[string]any) error {
			return rt.Set("other", 2)
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	var notified []string
	r.StateObservers = append(r.StateObservers, func(key string, _, newVal any) {
		notified = append(notified, key)
		if m, ok := newVal.(map[string]any); ok {
			m["injected"] = true
		}
	})

	if err := r.Action("touch_other", nil); err != nil {
		t.Fatal(err)
	}
	if len(notified) != 1 || notified[0] != "other" {
		t.Fatalf("expected only 'other' to notify, got %v", notified)
	}
	if _, leaked := r.Map("cfg")["injected"]; leaked {
		t.Fatal("observer mutated internal model map")
	}
}

func TestEditorRevertsOnViewFuncError(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		if rt.String("txt") == "x" {
			return widgets.Column(
				&widgets.Node{Type: "input", ID: "dup"},
				&widgets.Node{Type: "input", ID: "dup"},
			)
		}
		return widgets.Column(
			&widgets.Node{Type: "input", ID: "inp", Props: map[string]any{"bind": "txt"}},
		).SetID("root")
	}, map[string]any{"txt": ""}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.SetFocus("inp"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone)); err == nil {
		t.Fatal("expected ViewFunc validation error when txt == x")
	}
	if got := r.String("txt"); got != "" {
		t.Fatalf("expected model txt empty, got %q", got)
	}
	if got := r.State["inp"].Value; got != "" {
		t.Fatalf("expected editor state reverted to empty, got %q", got)
	}
}

func TestSetAndUpdateRollbackPreservesCursorAndAnchor(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		if rt.String("txt") == "a" {
			return widgets.Column(
				&widgets.Node{Type: "input", ID: "dup"},
				&widgets.Node{Type: "input", ID: "dup"},
			)
		}
		return widgets.Column(
			&widgets.Node{Type: "input", ID: "inp", Props: map[string]any{"bind": "txt"}},
		).SetID("root")
	}, map[string]any{"txt": "abcdef"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	var observerCalls int
	r.StateObservers = append(r.StateObservers, func(string, any, any) {
		observerCalls++
	})

	if err := r.SetFocus("inp"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		if err := r.Key(tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModShift)); err != nil {
			t.Fatal(err)
		}
	}
	before := *r.State["inp"]
	if before.Value != "abcdef" || before.Cursor != 2 || before.Anchor != 6 {
		t.Fatalf("unexpected initial selection state: %+v", before)
	}
	revBefore := r.Revision
	focusBefore := r.Focus

	if err := r.Set("txt", "a"); err == nil {
		t.Fatal("expected Set to fail on invalid ViewFunc tree")
	}
	afterSet := r.State["inp"]
	if r.String("txt") != "abcdef" || afterSet.Value != before.Value || afterSet.Cursor != before.Cursor || afterSet.Anchor != before.Anchor || r.Revision != revBefore || r.Focus != focusBefore || observerCalls != 0 {
		t.Fatalf("Set rollback corrupted state: txt=%q got=%+v want=%+v rev=%d/%d focus=%q/%q observers=%d",
			r.String("txt"), afterSet, before, r.Revision, revBefore, r.Focus, focusBefore, observerCalls)
	}

	if err := r.Update(map[string]any{"txt": "a"}); err == nil {
		t.Fatal("expected Update to fail on invalid ViewFunc tree")
	}
	afterUpdate := r.State["inp"]
	if r.String("txt") != "abcdef" || afterUpdate.Value != before.Value || afterUpdate.Cursor != before.Cursor || afterUpdate.Anchor != before.Anchor || r.Revision != revBefore || r.Focus != focusBefore || observerCalls != 0 {
		t.Fatalf("Update rollback corrupted state: txt=%q got=%+v want=%+v rev=%d/%d focus=%q/%q observers=%d",
			r.String("txt"), afterUpdate, before, r.Revision, revBefore, r.Focus, focusBefore, observerCalls)
	}

	if err := r.Set("txt", "x"); err != nil {
		t.Fatalf("valid Set failed: %v", err)
	}
	if got := r.State["inp"]; got.Value != "x" || got.Cursor != 1 || got.Anchor != -1 || observerCalls != 1 {
		t.Fatalf("valid Set did not sync editor cleanly: %+v observers=%d", got, observerCalls)
	}
}

func TestRemovedInlineActionsAreUnregistered(t *testing.T) {
	var userCalls, manualPrefixCalls, reuseVer int
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		step := rt.Int("step")
		ver := step
		return widgets.Column(
			widgets.Button(fmt.Sprintf("B%d", step)).SetID(fmt.Sprintf("btn_%d", step)).OnClickDo(func() {}),
			widgets.Button("Reuse").SetID("btn_reuse").OnClickDo(func() { reuseVer = ver }),
		).SetID("root")
	}, map[string]any{"step": 0}, map[string]GoActionFunc{
		"user_act":                 func(*Runtime, map[string]any) error { userCalls++; return nil },
		"__inline:manual:on_click": func(*Runtime, map[string]any) error { manualPrefixCalls++; return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	firstInline := r.Nodes["btn_0"].Props["on_click"].(string)
	initialCount := len(r.GoActions)

	for step := 1; step <= 10; step++ {
		if err := r.Set("step", step); err != nil {
			t.Fatal(err)
		}
	}

	if err := r.Action(firstInline, nil); err == nil {
		t.Fatalf("removed inline action %q remained callable", firstInline)
	}
	if r.GoActions[firstInline] != nil {
		t.Fatalf("removed inline action %q still retained in GoActions", firstInline)
	}
	if len(r.GoActions) != initialCount {
		t.Fatalf("GoActions leaked across reconciles: got %d, want %d", len(r.GoActions), initialCount)
	}
	if err := r.Action("user_act", nil); err != nil || userCalls != 1 {
		t.Fatalf("user_act broken: err=%v calls=%d", err, userCalls)
	}
	if err := r.Action("__inline:manual:on_click", nil); err != nil || manualPrefixCalls != 1 {
		t.Fatalf("user action with __inline prefix broken: err=%v calls=%d", err, manualPrefixCalls)
	}
	reuseAct := r.Nodes["btn_reuse"].Props["on_click"].(string)
	if err := r.Action(reuseAct, nil); err != nil || reuseVer != 10 {
		t.Fatalf("reused ID callback stale: err=%v ver=%d", err, reuseVer)
	}

	rRet, err := LoadNode(widgets.Column(
		widgets.Button("Old").SetID("old_btn").OnClickDo(func() {}),
	).SetID("root"), nil, map[string]GoActionFunc{
		"__inline:manual:on_click": func(*Runtime, map[string]any) error { return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer rRet.Close()
	oldInline := rRet.Nodes["old_btn"].Props["on_click"].(string)
	if err := rRet.Replace("old_btn", widgets.Button("New").SetID("new_btn").OnClickDo(func() {})); err != nil {
		t.Fatal(err)
	}
	if rRet.GoActions[oldInline] != nil {
		t.Fatalf("replaced node inline action %q remained in GoActions", oldInline)
	}
	if rRet.GoActions["__inline:manual:on_click"] == nil {
		t.Fatal("explicit user action with __inline prefix was deleted by Replace")
	}
}

func TestBoundEditorsSyncWithoutOnChange(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		&widgets.Node{Type: "input", ID: "inp1", Props: map[string]any{"bind": "shared"}},
		&widgets.Node{Type: "input", ID: "inp2", Props: map[string]any{"bind": "shared"}},
		&widgets.Node{Type: "text", ID: "lbl", Props: map[string]any{"bind": "shared"}},
	).SetID("root"), map[string]any{"shared": ""}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	var observerCalls int
	r.StateObservers = append(r.StateObservers, func(string, any, any) {
		observerCalls++
	})

	if err := r.SetFocus("inp1"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'a', 0)); err != nil {
		t.Fatal(err)
	}
	if r.Data["shared"] != "a" || r.State["inp1"].Value != "a" || r.State["inp2"].Value != "a" || observerCalls != 1 {
		t.Fatalf("Key did not sync sibling bound editor: data=%v inp1=%q inp2=%q obs=%d",
			r.Data["shared"], r.State["inp1"].Value, r.State["inp2"].Value, observerCalls)
	}

	if err := r.Paste("bc"); err != nil {
		t.Fatal(err)
	}
	if r.Data["shared"] != "abc" || r.State["inp1"].Value != "abc" || r.State["inp2"].Value != "abc" || observerCalls != 2 {
		t.Fatalf("Paste did not sync sibling bound editor: data=%v inp1=%q inp2=%q obs=%d",
			r.Data["shared"], r.State["inp1"].Value, r.State["inp2"].Value, observerCalls)
	}

	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlZ, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if r.Data["shared"] != "a" || r.State["inp1"].Value != "a" || r.State["inp2"].Value != "a" || observerCalls != 3 {
		t.Fatalf("Undo did not sync sibling bound editor: data=%v inp1=%q inp2=%q obs=%d",
			r.Data["shared"], r.State["inp1"].Value, r.State["inp2"].Value, observerCalls)
	}

	if err := r.SetFocus("inp2"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnd, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'z', 0)); err != nil {
		t.Fatal(err)
	}
	if r.Data["shared"] != "az" || r.State["inp1"].Value != "az" || r.State["inp2"].Value != "az" || observerCalls != 4 {
		t.Fatalf("Edit in second bound editor did not sync first: data=%v inp1=%q inp2=%q obs=%d",
			r.Data["shared"], r.State["inp1"].Value, r.State["inp2"].Value, observerCalls)
	}

	rr, err := LoadViewFunc(func(*Runtime) *widgets.Node {
		return widgets.Column(
			&widgets.Node{Type: "input", ID: "r1", Props: map[string]any{"bind": "shared"}},
			&widgets.Node{Type: "input", ID: "r2", Props: map[string]any{"bind": "shared"}},
		).SetID("root")
	}, map[string]any{"shared": ""}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer rr.Close()
	if err := rr.SetFocus("r1"); err != nil {
		t.Fatal(err)
	}
	if err := rr.Key(tcell.NewEventKey(tcell.KeyRune, 'q', 0)); err != nil {
		t.Fatal(err)
	}
	if rr.State["r1"].Value != "q" || rr.State["r2"].Value != "q" {
		t.Fatalf("reactive bound editors out of sync: r1=%q r2=%q", rr.State["r1"].Value, rr.State["r2"].Value)
	}
}

func TestBoundEditorOnChangeCannotExceedModelLimit(t *testing.T) {
	pad := strings.Repeat("p", core.MaxText-100)
	var onChangeErr error
	var chgCalls int
	r, err := LoadNode(widgets.Column(
		&widgets.Node{Type: "input", ID: "inp", Props: map[string]any{"bind": "txt", "on_change": "chg"}},
	).SetID("root"), map[string]any{
		"pad": pad,
		"txt": "",
	}, map[string]GoActionFunc{
		"chg": func(*Runtime, map[string]any) error {
			chgCalls++
			return onChangeErr
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.SetFocus("inp"); err != nil {
		t.Fatal(err)
	}
	if err := r.Paste(strings.Repeat("x", 200)); err == nil {
		t.Fatal("expected Paste exceeding aggregate model limit to fail")
	}
	if err := core.ValidateModel(r.Data); err != nil {
		t.Fatalf("model left invalid after failed Paste with on_change: %v", err)
	}
	if r.Data["txt"] != "" || r.State["inp"].Value != "" {
		t.Fatalf("oversized input leaked into model/editor: data=%q state=%q", r.Data["txt"], r.State["inp"].Value)
	}
	if err := r.Set("other", "ok"); err != nil {
		t.Fatalf("subsequent valid Set failed because model stayed oversized: %v", err)
	}

	onChangeErr = fmt.Errorf("business rejection")
	if err := r.Paste("ab"); err == nil {
		t.Fatal("expected business error")
	}
	if err := core.ValidateModel(r.Data); err != nil {
		t.Fatalf("model invalid after business error: %v", err)
	}
	if r.State["inp"].Value != "ab" || chgCalls == 0 {
		t.Fatalf("ordinary business error altered expected editor retention: val=%q calls=%d", r.State["inp"].Value, chgCalls)
	}
}

func TestHiddenSubtreeKeymapDoesNotInterceptWithoutFocus(t *testing.T) {
	var log []string
	r, err := LoadNode(widgets.Column(
		widgets.Box(
			widgets.Box().SetID("hidden_child").Key("y", "hidden_y"),
		).SetID("hidden_box").Prop("hidden", true).Key("x", "hidden_x"),
		widgets.Box().SetID("vis_box").Key("x", "vis_x"),
	).SetID("root").Key("g", "root_g"), nil, map[string]GoActionFunc{
		"hidden_x": func(*Runtime, map[string]any) error { log = append(log, "hidden_x"); return nil },
		"hidden_y": func(*Runtime, map[string]any) error { log = append(log, "hidden_y"); return nil },
		"vis_x":    func(*Runtime, map[string]any) error { log = append(log, "vis_x"); return nil },
		"root_g":   func(*Runtime, map[string]any) error { log = append(log, "root_g"); return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'x', 0)); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'y', 0)); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'g', 0)); err != nil {
		t.Fatal(err)
	}
	if strings.Join(log, ",") != "vis_x,root_g" {
		t.Fatalf("hidden subtree intercepted keys without focus: got %v, want [vis_x root_g]", log)
	}

	log = nil
	if err := r.Patch("hidden_box", map[string]any{"hidden": false}); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'y', 0)); err != nil {
		t.Fatal(err)
	}
	if strings.Join(log, ",") != "hidden_y" {
		t.Fatalf("unhidden subtree keymap failed: got %v, want [hidden_y]", log)
	}
}
