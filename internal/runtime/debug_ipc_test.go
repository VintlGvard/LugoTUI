package runtime

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/protocol"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

func TestInspectMetricsIsExplicitBoundedAndReadOnly(t *testing.T) {
	r := protocolRuntime(t)
	const inspect = `{"method":"inspect_metrics"}`
	if reply := r.AgentReply([]byte(inspect)); !bytes.Contains(reply, []byte(protocol.CodeUnknownCommand)) || r.devCapture() != nil {
		t.Fatalf("debug IPC enabled by default: %s", reply)
	}
	r.EnableDevTools(terminal.ParseKeySpec("F12"), [][]string{{"token"}})
	if reply := r.AgentReply([]byte(inspect)); !bytes.Contains(reply, []byte(protocol.CodeUnknownCommand)) {
		t.Fatalf("local inspector enabled IPC: %s", reply)
	}
	r.EnableIPCDebug()
	if err := r.Set("token", "private-model"); err != nil {
		t.Fatal(err)
	}
	r.devTools.show()
	r.devTools.key(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
	for range devEventLimit * 2 {
		r.Emit("private-action", "private-payload")
	}
	before := r.Revision
	wire := r.AgentReply([]byte(inspect))
	var reply struct {
		OK     bool
		Result struct {
			Version int `json:"protocol_version"`
			Frame   *devFrame
			Events  []devEvent
		}
	}
	if err := json.Unmarshal(wire, &reply); err != nil {
		t.Fatal(err)
	}
	if !reply.OK || reply.Result.Version != 1 || reply.Result.Frame != nil || len(reply.Result.Events) != devEventLimit {
		t.Fatalf("unexpected debug reply: %s", wire)
	}
	if len(wire) > 8<<10 || bytes.Contains(wire, []byte("private-")) || bytes.Contains(wire, []byte("token")) {
		t.Fatalf("unbounded or non-redacted debug reply: %s", wire)
	}
	for _, extra := range []string{`"packet":null`, `"action":"done"`, `"payload":{}`, `"path":["token"]`} {
		reply := r.AgentReply([]byte(`{"method":"inspect_metrics",` + extra + `}`))
		if !bytes.Contains(reply, []byte(protocol.CodeValidationError)) {
			t.Fatalf("debug request accepted %s: %s", extra, reply)
		}
	}
	if r.Revision != before || !bytes.Equal(wire, r.AgentReply([]byte(inspect))) {
		t.Fatal("inspect changed revision or drained diagnostics")
	}
	legacyEvents := r.AgentReply([]byte(`{"method":"events"}`))
	if !bytes.Contains(legacyEvents, []byte("private-action")) {
		t.Fatalf("inspection drained the legacy queue: %s", legacyEvents)
	}
}
