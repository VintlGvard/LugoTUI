package runtime

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestFailedActionRollsBackTitleMouseKeyBindingsAndInputState(t *testing.T) {
	root := widgets.Column(
		widgets.Input("").SetID("inp").Bind("val"),
		widgets.Text("hello").SetID("txt").Prop("selectable", true),
	).SetID("root")

	r, err := LoadNode(root, map[string]any{"val": "initial"}, map[string]GoActionFunc{
		"ok": func(*Runtime, map[string]any) error { return nil },
		"fail_mut": func(rt *Runtime, _ map[string]any) error {
			rt.SetTitle("Mutated Title")
			rt.SetMouse(false)
			rt.RegisterKeyBindings(core.NewKeyBinding([]string{"ctrl+k"}, "ok", "new binding"))
			rt.SetKeyBindingEnabled("ok", false)
			rt.SetLeader("ctrl+g", 2*time.Second)
			rt.ClearSelection()
			rt.ClearHover()
			rt.SetCopyOnSelect(true)
			return errors.New("rollback me")
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	r.SetTitleState("Initial Title")
	r.SetMouseState(true)
	r.RegisterKeyBindings(core.NewKeyBinding([]string{"ctrl+o"}, "ok", "orig"))
	r.SetLeader("ctrl+x", time.Second)
	r.hoveredID = "txt"
	r.selecting = true
	r.selection = core.SelectionState{
		NodeID:   "txt",
		Revision: r.Revision,
		Range: core.TextRange{
			Anchor: core.TextPos{Line: 0, Col: 0},
			Focus:  core.TextPos{Line: 0, Col: 3},
		},
		Active: true,
	}

	origBindings := r.KeyBindings()
	origMouse := *r.mouseOverride
	origEvents := len(r.Events)
	origSelection := r.Selection()

	err = r.Action("fail_mut", nil)
	if err == nil || !strings.Contains(err.Error(), "rollback me") {
		t.Fatalf("expected rollback error, got %v", err)
	}

	if got := r.Title(); got != "Initial Title" {
		t.Fatalf("Title leaked: got %q, want %q", got, "Initial Title")
	}
	if r.mouseOverride == nil || *r.mouseOverride != origMouse {
		t.Fatalf("mouseOverride leaked: got %v, want %v", r.mouseOverride, origMouse)
	}
	if !reflect.DeepEqual(r.KeyBindings(), origBindings) {
		t.Fatalf("KeyBindings leaked: got %+v, want %+v", r.KeyBindings(), origBindings)
	}
	if r.leaderKey != "ctrl+x" || r.chordTimeout != time.Second {
		t.Fatalf("leader leaked: key=%q timeout=%v", r.leaderKey, r.chordTimeout)
	}
	if r.HoveredID() != "txt" {
		t.Fatalf("hoveredID leaked: got %q, want %q", r.HoveredID(), "txt")
	}
	if !r.selecting || r.Selection() != origSelection {
		t.Fatalf("selection leaked: selecting=%v sel=%+v", r.selecting, r.Selection())
	}
	if r.copyOnSelect {
		t.Fatal("copyOnSelect leaked: expected false")
	}
	if len(r.Events) != origEvents {
		t.Fatalf("Events leaked: got %d, want %d", len(r.Events), origEvents)
	}
}

func TestFailedLuaActionFocusNextPreservesChordAndSelection(t *testing.T) {
	const src = `
local ui = require("ui")
return {
	view = ui.column {
		id = "root",
		ui.button { id = "a", text = "A" },
		ui.button { id = "b", text = "B" },
		ui.text { id = "txt", text = "hello", selectable = true },
		ui.overlay { id = "dlg", modal = true, hidden = true, ui.input { id = "m_in" } },
	},
	keymap = {
		["ctrl+x b"] = "noop",
	},
	actions = {
		noop = function() end,
		fail_nav = function()
			ui.focus_next()
			ui.focus_direction("down")
			error("nav boom")
		end,
	},
}
`
	r, err := Load(src)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	clk := core.NewVirtualClock(time.Unix(1000, 0))
	r.SetClock(clk)
	r.SetLeader("ctrl+x", 5*time.Second)

	if err := r.Key(tcell.NewEventKey(tcell.KeyCtrlX, 0, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if got := r.PendingChord(); got == "" {
		t.Fatal("expected pending chord after ctrl+x")
	}
	pendingBefore := r.PendingChord()

	r.selecting = true
	r.selection = core.SelectionState{
		NodeID:   "txt",
		Revision: r.Revision + 99,
		Range: core.TextRange{
			Anchor: core.TextPos{Line: 0, Col: 0},
			Focus:  core.TextPos{Line: 0, Col: 2},
		},
		Active: true,
	}
	selBefore := r.Selection()
	r.modalID = "stale_modal"

	if err := r.Action("fail_nav", nil); err == nil || !strings.Contains(err.Error(), "nav boom") {
		t.Fatalf("expected nav boom error, got %v", err)
	}

	if got := r.PendingChord(); got != pendingBefore {
		t.Fatalf("PendingChord leaked/cleared on failed Lua action: got %q, want %q", got, pendingBefore)
	}
	if !r.selecting || r.Selection() != selBefore {
		t.Fatalf("selection leaked/cleared on failed Lua action: selecting=%v sel=%+v", r.selecting, r.Selection())
	}
}

func TestSetUpdateAndActionPanicSafeRollback(t *testing.T) {
	shouldPanic := false
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		if shouldPanic {
			panic("view explode")
		}
		return widgets.Column(
			widgets.Input("").SetID("inp").Bind("name"),
			widgets.Text(rt.String("name")).SetID("lbl"),
		).SetID("root")
	}, map[string]any{"name": "alice"}, map[string]GoActionFunc{
		"act_panic": func(rt *Runtime, _ map[string]any) error {
			if err := rt.Set("name", "charlie"); err != nil {
				return err
			}
			rt.SetTitle("Dirty")
			var ran atomic.Int32
			if err := rt.StageEffect(Effect{
				Action: "act_panic",
				Work: func(context.Context) (map[string]any, error) {
					ran.Add(1)
					return nil, nil
				},
			}); err != nil {
				return err
			}
			shouldPanic = true
			return nil
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	r.SetTitleState("Clean")
	revBefore := r.Revision
	modelRevBefore := r.modelRev

	shouldPanic = true
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = r.Set("name", "bob")
	}()
	shouldPanic = false
	if recovered != "view explode" {
		t.Fatalf("expected panic from Set to propagate, got %v", recovered)
	}
	if r.String("name") != "alice" || r.State["inp"].Value != "alice" || r.Revision != revBefore || r.modelRev != modelRevBefore {
		t.Fatalf("Set panic leaked state: data=%q widget=%q rev=%d/%d modelRev=%d/%d",
			r.String("name"), r.State["inp"].Value, r.Revision, revBefore, r.modelRev, modelRevBefore)
	}

	shouldPanic = true
	recovered = nil
	func() {
		defer func() { recovered = recover() }()
		_ = r.Update(map[string]any{"name": "dave", "extra": 42})
	}()
	shouldPanic = false
	if recovered != "view explode" {
		t.Fatalf("expected panic from Update to propagate, got %v", recovered)
	}
	if r.String("name") != "alice" || r.Data["extra"] != nil || r.State["inp"].Value != "alice" || r.Revision != revBefore {
		t.Fatalf("Update panic leaked state: data=%+v widget=%q rev=%d", r.Data, r.State["inp"].Value, r.Revision)
	}

	recovered = nil
	func() {
		defer func() { recovered = recover() }()
		_ = r.Action("act_panic", nil)
	}()
	shouldPanic = false
	if recovered != "view explode" {
		t.Fatalf("expected panic from Action to propagate, got %v", recovered)
	}
	if r.String("name") != "alice" || r.State["inp"].Value != "alice" || r.Title() != "Clean" || r.Revision != revBefore || r.inAction || r.inRender {
		t.Fatalf("Action panic leaked state: data=%q widget=%q title=%q rev=%d inAction=%v inRender=%v",
			r.String("name"), r.State["inp"].Value, r.Title(), r.Revision, r.inAction, r.inRender)
	}
}

func TestRuntimeFieldsTransactionClassified(t *testing.T) {
	transactional := map[string]bool{
		"Root":               true,
		"Nodes":              true,
		"treeIndex":          true,
		"State":              true,
		"Data":               true,
		"Focus":              true,
		"Theme":              true,
		"Revision":           true,
		"AnimationRevision":  true,
		"keymap":             true,
		"effectiveKeymap":    true,
		"compiledKeymap":     true,
		"keyBindings":        true,
		"leaderKey":          true,
		"chordTimeout":       true,
		"chord":              true,
		"spatialNav":         true,
		"Staged":             true,
		"Events":             true,
		"modalID":            true,
		"PreviousFocus":      true,
		"focusStack":         true,
		"focusEpoch":         true,
		"focusLifecycle":     true,
		"dragID":             true,
		"hoveredID":          true,
		"selecting":          true,
		"selection":          true,
		"selectionSource":    true,
		"copyOnSelect":       true,
		"mouseDown":          true,
		"downButton":         true,
		"lastClickX":         true,
		"lastClickY":         true,
		"lastClickButton":    true,
		"lastClickTime":      true,
		"clickCount":         true,
		"backdropPress":      true,
		"stagedFocus":        true,
		"stagedScroll":       true,
		"stagedClipboard":    true,
		"Clipboard":          true,
		"StateObservers":     true,
		"Inline":             true,
		"InlineHeight":       true,
		"screenSize":         true,
		"readsViewport":      true,
		"AltScreen":          true,
		"windowUnfocused":    true,
		"mouseOverride":      true,
		"title":              true,
		"GoActions":          true,
		"inlineActionKeys":   true,
		"inlineActionsDirty": true,
		"memo":               true,
		"memoRender":         true,
		"actionsRev":         true,
		"CommandGuard":       true,
		"stagedEffects":      true,
		"layoutValid":        true,
		"themeRev":           true,
		"baseTheme":          true,
		"overlayIndex":       true,
		"hasAnchors":         true,
		"hasVirtualLists":    true,
		"hasCursorAnchors":   true,
		"hasTabs":            true,
		"hasTooltips":        true,
		"modelRev":           true,
		"structureRev":       true,
	}
	nonTransactional := map[string]bool{
		"L":                 true,
		"actions":           true,
		"declaredTheme":     true,
		"luaStyles":         true,
		"luaWatch":          true,
		"luaRender":         true,
		"inWatch":           true,
		"clock":             true,
		"tasks":             true,
		"ChunkName":         true,
		"closed":            true,
		"inAction":          true,
		"inRender":          true,
		"buildingSlot":      true,
		"focusEventDepth":   true,
		"observerDepth":     true,
		"nestedTxnErr":      true,
		"closeLatch":        true,
		"lastTxnHadEffects": true,
		"devDiagnostic":     true,
		"anchorDiagnostic":  true,
		"layoutSizeKnown":   true,
		"AllowHostActions":  true,
		"ViewFunc":          true,
		"slotBuilders":      true,
		"RequestPasteFn":    true,
		"RequestExecFn":     true,
		"RequestSuspendFn":  true,
		"cellBuf":           true,
		"devTools":          true,
		"measureCache":      true,
		"lastLayoutW":       true,
		"lastLayoutH":       true,
		"lastLayoutRev":     true,
		"lastScrollDigest":  true,
		"generation":        true,
	}
	deepClonedOrReplaced := map[string]bool{
		"overlayIndex":     true,
		"Root":             true,
		"Nodes":            true,
		"treeIndex":        true,
		"memoRender":       true,
		"State":            true,
		"Data":             true,
		"keymap":           true,
		"effectiveKeymap":  true,
		"compiledKeymap":   true,
		"keyBindings":      true,
		"chord":            true,
		"Staged":           true,
		"Events":           true,
		"focusStack":       true,
		"stagedFocus":      true,
		"stagedScroll":     true,
		"stagedClipboard":  true,
		"StateObservers":   true,
		"mouseOverride":    true,
		"GoActions":        true,
		"inlineActionKeys": true,
		"stagedEffects":    true,
	}

	rt := reflect.TypeOf(Runtime{})
	seen := make(map[string]bool, rt.NumField())
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		seen[f.Name] = true
		inTx := transactional[f.Name]
		inNonTx := nonTransactional[f.Name]
		if inTx && inNonTx {
			t.Errorf("Runtime.%s classified as both transactional and non-transactional", f.Name)
		}
		if !inTx && !inNonTx {
			t.Errorf("Runtime.%s (%s) is not classified for transaction snapshots", f.Name, f.Type)
		}
		if inTx {
			switch f.Type.Kind() {
			case reflect.Map, reflect.Slice, reflect.Pointer:
				if !deepClonedOrReplaced[f.Name] {
					t.Errorf("transactional reference field Runtime.%s (%s) must be accounted for in snapshot cloning", f.Name, f.Type)
				}
			}
		}
	}
	for name := range transactional {
		if !seen[name] {
			t.Errorf("stale transactional field classification: %s", name)
		}
	}
	for name := range nonTransactional {
		if !seen[name] {
			t.Errorf("stale non-transactional field classification: %s", name)
		}
	}
}

func TestMutationDuringViewFuncRejected(t *testing.T) {
	var initSetErr error
	initRT, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		initSetErr = rt.Set("x", 1)
		return widgets.Text("ok").SetID("lbl")
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	initRT.Close()
	if !errors.Is(initSetErr, ErrMutationDuringRender) {
		t.Fatalf("expected ErrMutationDuringRender during LoadViewFunc, got %v", initSetErr)
	}

	var renderErr, updateErr, focusErr, effectErr error
	mutateInRender := false
	renderCalls := 0
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		renderCalls++
		if mutateInRender && renderCalls <= 5 {
			renderErr = rt.Set("count", rt.Int("count")+1)
			updateErr = rt.Update(map[string]any{"count": 99})
			focusErr = rt.SetFocus("lbl")
			effectErr = rt.StageEffect(Effect{
				Action: "bump",
				Work:   func(context.Context) (map[string]any, error) { return nil, nil },
			})
		}
		return widgets.Text(rt.String("label", "ok")).SetID("lbl")
	}, map[string]any{"count": 0}, map[string]GoActionFunc{
		"bump": func(rt *Runtime, _ map[string]any) error {
			return rt.Set("label", "next")
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	mutateInRender = true
	if err := r.Set("label", "from_set"); err != nil {
		t.Fatalf("Set failed unexpectedly: %v", err)
	}
	if renderErr == nil || !strings.Contains(renderErr.Error(), "mutation during render") {
		t.Fatalf("expected mutation during render error inside Set->ViewFunc, got %v", renderErr)
	}
	if !errors.Is(updateErr, ErrMutationDuringRender) || !errors.Is(focusErr, ErrMutationDuringRender) || !errors.Is(effectErr, ErrMutationDuringRender) {
		t.Fatalf("expected ErrMutationDuringRender for Update/SetFocus/StageEffect, got update=%v focus=%v effect=%v", updateErr, focusErr, effectErr)
	}
	if r.Int("count") != 0 {
		t.Fatalf("count mutated during render: %d", r.Int("count"))
	}

	renderErr = nil
	if err := r.Action("bump", nil); err != nil {
		t.Fatalf("Action failed unexpectedly: %v", err)
	}
	if renderErr == nil || !strings.Contains(renderErr.Error(), "mutation during render") {
		t.Fatalf("expected mutation during render error inside Action->ViewFunc, got %v", renderErr)
	}
	if r.Int("count") != 0 {
		t.Fatalf("count mutated during Action->ViewFunc: %d", r.Int("count"))
	}
}
