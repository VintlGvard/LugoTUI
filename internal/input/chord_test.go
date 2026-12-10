package input

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func TestChordStateMachineAndLeader(t *testing.T) {
	clk := &fakeClock{now: time.Unix(1000, 0)}
	st := &ChordState{
		Clock:   clk,
		Leader:  "ctrl+k",
		Timeout: 500 * time.Millisecond,
	}
	ck := CompileKeymapStringWithLeader(map[string]string{
		"ctrl+x b": "switch_buf",
		"g g":      "top",
		"leader w": "save_doc",
		"ctrl+c":   "copy",
		"ctrl+c a": "append_copy",
		"ctrl+z d": "sub_prefix",
	}, st.Leader)

	act, status := ck.MatchChord(st, tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModCtrl))
	if status != ChordMatched || act != "copy" || st.Active() {
		t.Fatalf("prefix collision failed: status=%v act=%q active=%v", status, act, st.Active())
	}

	act, status = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyCtrlX, 0, tcell.ModCtrl))
	if status != ChordPending || act != "" || !st.Active() || st.Pending() != "ctrl+x" {
		t.Fatalf("expected pending ctrl+x, got status=%v act=%q pending=%q", status, act, st.Pending())
	}

	act, status = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyRune, 'b', tcell.ModNone))
	if status != ChordMatched || act != "switch_buf" || st.Active() || st.Pending() != "" {
		t.Fatalf("expected switch_buf match, got status=%v act=%q active=%v", status, act, st.Active())
	}

	act, status = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyCtrlK, 0, tcell.ModCtrl))
	if status != ChordPending || st.Pending() != "ctrl+k" {
		t.Fatalf("expected pending leader ctrl+k, got status=%v pending=%q", status, st.Pending())
	}
	act, status = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyRune, 'w', tcell.ModNone))
	if status != ChordMatched || act != "save_doc" || st.Active() {
		t.Fatalf("expected save_doc from leader+w, got status=%v act=%q", status, act)
	}

	_, status = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if status != ChordPending {
		t.Fatalf("expected pending g, got %v", status)
	}
	_, status = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone))
	if status != ChordCancelled || st.Active() {
		t.Fatalf("expected Esc cancel, got status=%v active=%v", status, st.Active())
	}

	_, _ = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyCtrlZ, 0, tcell.ModCtrl))
	_, status = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone))
	if status != ChordMismatch || st.Active() {
		t.Fatalf("expected mismatch reset, got status=%v active=%v", status, st.Active())
	}

	_, _ = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	clk.Advance(499 * time.Millisecond)
	if st.Expire(clk.Now()) || !st.Active() {
		t.Fatal("chord should not expire before timeout")
	}
	clk.Advance(1 * time.Millisecond)
	if !st.Expire(clk.Now()) || st.Active() || st.Pending() != "" {
		t.Fatal("chord must expire at exact deadline")
	}

	_, _ = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	clk.Advance(2 * time.Second)
	act, status = ck.MatchChord(st, tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if status != ChordPending || act != "" || st.Pending() != "g" {
		t.Fatalf("expired chord should restart on next key, got status=%v act=%q pending=%q", status, act, st.Pending())
	}
}

func TestChordResetsOnScopeSwitchAndEsc(t *testing.T) {
	clk := &fakeClock{now: time.Unix(2000, 0)}
	chord := &ChordState{Clock: clk, Timeout: time.Second}
	focusState := &State{Chord: chord}

	var dispatched []string
	modalHidden := false
	build := func() *widgets.Node {
		modal := widgets.Box(widgets.Button("OK", "ok").SetID("m_btn")).SetID("dlg").Modal(true).Hidden(modalHidden)
		return widgets.Box(
			widgets.Button("Main", "main_act").SetID("main_btn"),
			modal,
		).SetID("root")
	}
	root := build()
	nodes := map[string]*widgets.Node{
		"root":     root,
		"main_btn": widgets.FindNode(root, "main_btn"),
		"dlg":      widgets.FindNode(root, "dlg"),
		"m_btn":    widgets.FindNode(root, "m_btn"),
	}
	modalHidden = true
	nodes["dlg"].Props["hidden"] = true

	km := map[string]string{"g g": "go_top"}
	opts := Options{
		Focus:          focusState,
		Keymap:         km,
		CompiledKeymap: CompileKeymapString(km),
		Chord:          chord,
	}
	ctx := &widgets.Context{
		Root:  root,
		Nodes: nodes,
		State: map[string]*state.WidgetState{"main_btn": {}, "m_btn": {}},
		Focus: "main_btn",
		Command: func(cmd core.Command) error {
			dispatched = append(dispatched, cmd.ID)
			return nil
		},
	}

	if err := HandleKey(ctx, opts, tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if chord.Pending() != "g" {
		t.Fatalf("expected pending 'g', got %q", chord.Pending())
	}

	nodes["dlg"].Props["hidden"] = false
	if err := HandleKey(ctx, opts, tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if chord.Active() {
		t.Fatal("chord should reset when modal scope opens instead of matching across scopes")
	}
	if len(dispatched) != 0 {
		t.Fatalf("unexpected dispatched actions across scope change: %v", dispatched)
	}
}

func TestChordPersistsAcrossHandleKeyWithNamedRoot(t *testing.T) {
	clk := &fakeClock{now: time.Unix(3000, 0)}
	chord := &ChordState{Clock: clk, Timeout: time.Second}
	focusState := &State{Chord: chord}

	root := widgets.Box(widgets.Button("OK", "ok").SetID("btn")).SetID("root")
	km := map[string]string{"g g": "go_top"}
	opts := Options{
		Focus:          focusState,
		Keymap:         km,
		CompiledKeymap: CompileKeymapString(km),
		Chord:          chord,
	}
	var actions []string
	ctx := &widgets.Context{
		Root:  root,
		Nodes: map[string]*widgets.Node{"root": root, "btn": widgets.FindNode(root, "btn")},
		State: map[string]*state.WidgetState{"btn": {}},
		Focus: "btn",
		Command: func(cmd core.Command) error {
			actions = append(actions, cmd.ID)
			return nil
		},
	}

	if err := HandleKey(ctx, opts, tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	ReconcileFocus(ctx, focusState)
	if chord.Pending() != "g" {
		t.Fatalf("ReconcileFocus with named root must keep pending chord, got %q", chord.Pending())
	}
	if err := HandleKey(ctx, opts, tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if len(actions) != 1 || actions[0] != "go_top" {
		t.Fatalf("expected [go_top], got %v", actions)
	}
}
