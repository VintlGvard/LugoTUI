package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func protocolRuntime(t *testing.T) *Runtime {
	t.Helper()
	r, err := Load(`local ui=require('ui'); return {view=ui.text{id='text',text='before'},actions={done=function() ui.patch('text',{text='after'}) end, fail=function() error('boom') end, invalid=function() ui.patch('text',{width=-1}) end}}`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r
}

func TestProtocolCodes(t *testing.T) {
	r := protocolRuntime(t)
	cases := []struct{ request, code string }{
		{`{`, protocol.CodeInvalidJSON},
		{`{"extra":1,`, protocol.CodeInvalidJSON},
		{`{} {}`, protocol.CodeInvalidJSON},
		{`{"method":"snapshot","extra":1}`, protocol.CodeValidationError},
		{`{"method":1}`, protocol.CodeValidationError},
		{`{"method":"missing"}`, protocol.CodeUnknownCommand},
		{`{"method":"message","action":"missing"}`, protocol.CodeValidationError},
		{`{"method":"message","action":"fail"}`, protocol.CodeLuaError},
		{`{"method":"apply","packet":{"revision":999}}`, protocol.CodeRevisionConflict},
		{`{"method":"apply","packet":{"operations":[{"op":"missing"}]}}`, protocol.CodeValidationError},
		{`{"method":"apply","packet":{"operations":[{"op":"patch","id":"missing"}]}}`, protocol.CodeValidationError},
		{`{"method":"apply","packet":{"operations":[{"op":"replace","id":"text","tree":{"extra":1}}]}}`, protocol.CodeValidationError},
	}
	for _, tc := range cases {
		t.Run(tc.request, func(t *testing.T) {
			var reply map[string]any
			if err := json.Unmarshal(r.AgentReply([]byte(tc.request)), &reply); err != nil {
				t.Fatal(err)
			}
			if reply["ok"] != false || reply["code"] != tc.code || reply["error"] == "" {
				t.Fatalf("reply: %v; want %s", reply, tc.code)
			}
		})
	}
	err := r.ApplyJSON([]byte(`{"revision":999}`))
	var detail *protocol.ProtocolError
	if !errors.As(fmt.Errorf("wrapped: %w", err), &detail) || protocol.ErrorCode(err) != protocol.CodeRevisionConflict || detail.Unwrap() == nil || err.Error() != "stale revision: have 0" {
		t.Fatalf("revision error: %v", err)
	}
	r.Close()
	var reply map[string]any
	if err := json.Unmarshal(r.AgentReply([]byte(`{"method":"message","action":"done"}`)), &reply); err != nil {
		t.Fatal(err)
	}
	if reply["code"] != protocol.CodeInternalError {
		t.Fatalf("closed reply: %v", reply)
	}
}

func TestProtocolWrappedNodeError(t *testing.T) {
	err := fmt.Errorf("action: %w", &core.NodeError{Err: errors.New("bad property")})
	if protocol.ErrorCode(err) != protocol.CodeValidationError {
		t.Fatalf("node error code: %s", protocol.ErrorCode(err))
	}
}

func TestProtocolSnapshotAndMarshalFailure(t *testing.T) {
	r := protocolRuntime(t)
	var reply struct {
		OK     bool                       `json:"ok"`
		Result map[string]json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(r.AgentReply([]byte(`{"method":"snapshot"}`)), &reply); err != nil {
		t.Fatal(err)
	}
	if !reply.OK || string(reply.Result["protocol_version"]) != "1" {
		t.Fatalf("snapshot: %+v", reply)
	}
	for _, key := range []string{"Revision", "Focus", "Nodes"} {
		if _, ok := reply.Result[key]; !ok {
			t.Fatalf("missing %s", key)
		}
	}
	var failure map[string]any
	if err := json.Unmarshal(protocol.ReplyJSON(make(chan int), nil), &failure); err != nil {
		t.Fatal(err)
	}
	if failure["code"] != protocol.CodeInternalError {
		t.Fatal(failure)
	}
}

func TestTaskPanicAndLimitCodes(t *testing.T) {
	r := protocolRuntime(t)
	id, err := r.StartTask("done", func(context.Context) (map[string]any, error) { panic("boom") })
	if err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-r.TaskResults():
		if result.ID != id || result.Err == nil || !strings.Contains(result.Err.Error(), "task panic: boom") {
			t.Fatalf("result: %+v", result)
		}
		if err := r.HandleTask(result); err != result.Err || protocol.ErrorCode(err) != protocol.CodeInternalError {
			t.Fatalf("callback error: %v", err)
		}
		if r.tasks.ActiveCount() != 0 || widgets.Str(r.Nodes["text"], "text", "") != "before" {
			t.Fatal("failed task invoked action or leaked slot")
		}
	case <-time.After(time.Second):
		t.Fatal("panic result missing")
	}
	for i := 0; i < 32; i++ {
		_, err := r.StartTask("done", func(ctx context.Context) (map[string]any, error) { <-ctx.Done(); return nil, ctx.Err() })
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = r.StartTask("done", func(context.Context) (map[string]any, error) { return nil, nil })
	if protocol.ErrorCode(fmt.Errorf("wrapped: %w", err)) != protocol.CodeTaskLimitExceeded || err.Error() != "32 task limit reached" {
		t.Fatalf("limit: %v", err)
	}
	results := r.TaskResults()
	r.Close()
	select {
	case _, ok := <-results:
		if !ok {
			t.Fatal("results channel closed")
		}
	default:
	}
}

func TestApplyJSONRejectedInReactiveViewFuncMode(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Column(widgets.Textf("count=%d", rt.Int("n")).SetID("lbl")).SetID("root")
	}, map[string]any{"n": 1}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.Patch("lbl", map[string]any{"text": "patched"}); err == nil {
		t.Fatal("expected Patch to fail in ViewFunc mode")
	}

	revBefore := r.Revision
	packet := fmt.Sprintf(`{"revision":%d,"operations":[{"op":"patch","id":"lbl","props":{"text":"via_ipc"}}]}`, revBefore)
	if err := r.ApplyJSON([]byte(packet)); err == nil || protocol.ErrorCode(err) != protocol.CodeValidationError {
		t.Fatalf("expected ApplyJSON to reject ViewFunc mode with validation_error, got: %v", err)
	}
	if r.Revision != revBefore || widgets.Str(r.Nodes["lbl"], "text", "") != "count=1" {
		t.Fatalf("ApplyJSON mutated reactive tree/revision: rev=%d/%d text=%q", r.Revision, revBefore, widgets.Str(r.Nodes["lbl"], "text", ""))
	}

	req := fmt.Sprintf(`{"method":"apply","packet":%s}`, packet)
	var reply map[string]any
	if err := json.Unmarshal(r.AgentReply([]byte(req)), &reply); err != nil {
		t.Fatal(err)
	}
	if reply["ok"] != false || reply["code"] != protocol.CodeValidationError {
		t.Fatalf("expected IPC apply rejection in ViewFunc mode, got: %+v", reply)
	}
	if r.Revision != revBefore || widgets.Str(r.Nodes["lbl"], "text", "") != "count=1" {
		t.Fatalf("IPC apply mutated reactive tree/revision: rev=%d/%d text=%q", r.Revision, revBefore, widgets.Str(r.Nodes["lbl"], "text", ""))
	}
}

func TestSnapshotInheritsHiddenFromAncestors(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Box(
			widgets.Column(
				widgets.Button("HiddenChild").SetID("hidden_btn"),
			).SetID("nested_col"),
		).SetID("hidden_box").Prop("hidden", true),
		widgets.Button("Visible").SetID("vis_btn"),
		widgets.Scroll(
			widgets.Text("line1").SetID("s1").Height(1),
			widgets.Text("line2").SetID("s2").Height(1),
		).SetID("scr").Height(1),
	).SetID("root"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	readSnap := func() (bool, map[string]bool) {
		t.Helper()
		b, err := r.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		var snap struct {
			LayoutValid bool
			Nodes       []struct {
				ID      string
				Visible bool
			}
		}
		if err := json.Unmarshal(b, &snap); err != nil {
			t.Fatal(err)
		}
		m := make(map[string]bool, len(snap.Nodes))
		for _, n := range snap.Nodes {
			m[n.ID] = n.Visible
		}
		return snap.LayoutValid, m
	}

	valid, vis := readSnap()
	if valid {
		t.Fatal("expected LayoutValid=false before Draw")
	}
	if vis["hidden_box"] || vis["nested_col"] || vis["hidden_btn"] || !vis["vis_btn"] {
		t.Fatalf("unexpected pre-Draw visibility: %+v", vis)
	}

	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(40, 10)
	r.Draw(s, "")

	valid, vis = readSnap()
	if !valid || vis["hidden_box"] || vis["nested_col"] || vis["hidden_btn"] || !vis["vis_btn"] || !vis["s1"] || vis["s2"] {
		t.Fatalf("unexpected post-Draw visibility (valid=%v): %+v", valid, vis)
	}

	if err := r.Patch("hidden_box", map[string]any{"hidden": false}); err != nil {
		t.Fatal(err)
	}
	r.Draw(s, "")
	_, vis = readSnap()
	if !vis["hidden_box"] || !vis["nested_col"] || !vis["hidden_btn"] {
		t.Fatalf("expected unhidden subtree visible after Draw: %+v", vis)
	}

	if err := r.Patch("hidden_box", map[string]any{"hidden": true}); err != nil {
		t.Fatal(err)
	}
	r.Draw(s, "")
	_, vis = readSnap()
	if vis["hidden_box"] || vis["nested_col"] || vis["hidden_btn"] {
		t.Fatalf("expected hidden subtree invisible after Draw: %+v", vis)
	}
}

func TestSnapshotLayoutValidInvalidatedBeforeNextDraw(t *testing.T) {
	r, err := LoadNode(widgets.Column(
		widgets.Box(widgets.Button("Reveal").SetID("rev_btn")).SetID("box").Prop("hidden", true),
		widgets.Text("old").SetID("lbl").Prop("bind", "txt"),
		widgets.Scroll(
			widgets.Text("a").SetID("sa").Height(1),
			widgets.Text("b").SetID("sb").Height(1),
		).SetID("scr").Height(1),
	).SetID("root"), map[string]any{"txt": "old"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(40, 10)
	r.Draw(s, "")

	readSnap := func() (bool, map[string]bool) {
		t.Helper()
		b, err := r.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		var snap struct {
			LayoutValid bool
			Nodes       []struct {
				ID      string
				Visible bool
			}
		}
		if err := json.Unmarshal(b, &snap); err != nil {
			t.Fatal(err)
		}
		m := make(map[string]bool, len(snap.Nodes))
		for _, n := range snap.Nodes {
			m[n.ID] = n.Visible
		}
		return snap.LayoutValid, m
	}

	if valid, _ := readSnap(); !valid {
		t.Fatal("expected LayoutValid=true after Draw")
	}

	if err := r.Patch("box", map[string]any{"hidden": false}); err != nil {
		t.Fatal(err)
	}
	valid, vis := readSnap()
	if valid {
		t.Fatal("expected LayoutValid=false immediately after Patch before next Draw")
	}
	if !vis["box"] || !vis["rev_btn"] {
		t.Fatalf("expected unhidden subtree visible in pre-Draw snapshot: %+v", vis)
	}

	r.Draw(s, "")
	if valid, _ := readSnap(); !valid {
		t.Fatal("expected LayoutValid=true after redraw")
	}

	if err := r.Set("txt", "updated text"); err != nil {
		t.Fatal(err)
	}
	if valid, _ := readSnap(); valid {
		t.Fatal("expected LayoutValid=false after retained Set before next Draw")
	}

	r.Draw(s, "")
	if err := r.Replace("lbl", widgets.Text("replaced").SetID("lbl")); err != nil {
		t.Fatal(err)
	}
	if valid, _ := readSnap(); valid {
		t.Fatal("expected LayoutValid=false after Replace before next Draw")
	}

	r.Draw(s, "")
	if err := r.SetFocus("scr"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyDown, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if valid, _ := readSnap(); valid {
		t.Fatal("expected LayoutValid=false after Scroll change before next Draw")
	}
}
