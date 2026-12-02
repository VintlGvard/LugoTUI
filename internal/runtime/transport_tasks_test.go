package runtime

import (
	"bufio"
	"bytes"
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
	"github.com/VintlGvard/LugoTUI/internal/transport"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func shortSocketPath(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp(".", ".sock-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return filepath.Join(dir, "agent.sock")
}

func TestAgentPacketTextLimit(t *testing.T) {
	requests := make(chan transport.AgentRequest, 1)
	path := shortSocketPath(t)
	stop, err := transport.ServeAgent(path, requests, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	for _, tc := range []struct {
		name, ending string
		size         int
	}{
		{"LF", "\n", core.MaxText},
		{"CRLF", "\r\n", core.MaxText},
		{"oversize", "\n", core.MaxText + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn, err := net.Dial("unix", path)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
				t.Fatal(err)
			}
			packet := append(bytes.Repeat([]byte(" "), tc.size-2), '{', '}')
			if _, err := conn.Write(append(packet, tc.ending...)); err != nil {
				t.Fatal(err)
			}
			if tc.size > core.MaxText {
				if _, err := bufio.NewReader(conn).ReadString('\n'); err == nil {
					t.Fatal("oversized packet accepted")
				} else if err, ok := err.(net.Error); ok && err.Timeout() {
					t.Fatal("oversized packet did not close connection")
				}
				select {
				case <-requests:
					t.Fatal("oversized packet forwarded")
				default:
				}
				return
			}
			select {
			case request := <-requests:
				if !bytes.Equal(request.Data, packet) {
					t.Fatalf("packet length = %d, want %d", len(request.Data), len(packet))
				}
				request.Reply <- []byte("{}")
			case <-time.After(time.Second):
				t.Fatal("maximum-size packet rejected")
			}
			if _, err := bufio.NewReader(conn).ReadString('\n'); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTaskCompletionReleasesContext(t *testing.T) {
	r := protocolRuntime(t)
	contexts := make(chan context.Context, 1)
	_, err := r.StartTask("done", func(ctx context.Context) (map[string]any, error) {
		contexts <- ctx
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var result TaskResult
	select {
	case result = <-r.TaskResults():
	case <-time.After(time.Second):
		t.Fatal("task result missing")
	}
	ctx := <-contexts
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("completed task retained live context until HandleTask")
	}
	if err := r.HandleTask(result); err != nil {
		t.Fatal(err)
	}
	if widgets.Str(r.Nodes["text"], "text", "") != "after" || r.tasks.ActiveCount() != 0 {
		t.Fatal("context cleanup discarded completed result or retained task slot")
	}
}

func TestAgentReplyDoesNotMutateBuffer(t *testing.T) {
	requests := make(chan transport.AgentRequest, 1)
	path := shortSocketPath(t)
	stop, err := transport.ServeAgent(path, requests, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("{}\n")); err != nil {
		t.Fatal(err)
	}
	var request transport.AgentRequest
	select {
	case request = <-requests:
	case <-time.After(time.Second):
		t.Fatal("request missing")
	}
	buffer := []byte("{}!")
	request.Reply <- buffer[:2]
	if reply, err := bufio.NewReader(conn).ReadString('\n'); err != nil || reply != "{}\n" {
		t.Fatalf("reply = %q, error = %v", reply, err)
	}
	stop()
	if string(buffer) != "{}!" {
		t.Fatalf("reply buffer mutated: %q", buffer)
	}
}

func TestServeAgentKeepsIdlePersistentConnectionAlive(t *testing.T) {
	requests := make(chan transport.AgentRequest, 2)
	path := shortSocketPath(t)
	stop, err := transport.ServeAgent(path, requests, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	go func() {
		for req := range requests {
			req.Reply <- []byte(`{"ok":true}`)
		}
	}()
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	reader := bufio.NewReader(conn)
	if _, err := conn.Write([]byte("{}\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2100 * time.Millisecond)
	if _, err := conn.Write([]byte("{}\n")); err != nil {
		t.Fatalf("write after 2.1s idle failed: %v", err)
	}
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatalf("persistent agent connection dropped after 2.1s idle: %v", err)
	}
}

func TestStartTaskNamedCountsStillRunningWorkers(t *testing.T) {
	r, err := LoadNode(widgets.Text("ok").SetID("t"), nil, map[string]GoActionFunc{
		"done": func(*Runtime, map[string]any) error { return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	release := make(chan struct{})
	defer close(release)

	for i := 0; i < 32; i++ {
		if _, err := r.StartTaskNamed("job", "done", func(context.Context) (map[string]any, error) {
			<-release
			return nil, nil
		}); err != nil {
			t.Fatalf("task %d failed: %v", i, err)
		}
	}

	if _, err := r.StartTaskNamed("job", "done", func(context.Context) (map[string]any, error) {
		return nil, nil
	}); protocol.ErrorCode(err) != protocol.CodeTaskLimitExceeded {
		t.Fatalf("expected CodeTaskLimitExceeded when 32 workers still running, got %v", err)
	}
}

func TestServeAgentReturnsBusyOnFifthConnection(t *testing.T) {
	requests := make(chan transport.AgentRequest, 4)
	path := shortSocketPath(t)
	stop, err := transport.ServeAgent(path, requests, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	var conns []net.Conn
	for i := 0; i < 4; i++ {
		c, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		conns = append(conns, c)
	}
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()

	fifth, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer fifth.Close()

	line, err := bufio.NewReader(fifth).ReadString('\n')
	if err != nil {
		t.Fatalf("expected structured busy response, got err: %v", err)
	}
	if !strings.Contains(line, `"code":"busy"`) {
		t.Fatalf("expected busy code, got %q", line)
	}
}
