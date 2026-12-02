package engine

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/protocol"
	"github.com/VintlGvard/LugoTUI/internal/transport"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	lua "github.com/yuin/gopher-lua"
)

const (
	CodeInvalidJSON       = protocol.CodeInvalidJSON
	CodeUnknownCommand    = protocol.CodeUnknownCommand
	CodeValidationError   = protocol.CodeValidationError
	CodeRevisionConflict  = protocol.CodeRevisionConflict
	CodeLuaError          = protocol.CodeLuaError
	CodeTaskLimitExceeded = protocol.CodeTaskLimitExceeded
	CodeInternalError     = protocol.CodeInternalError
)

type ProtocolError = protocol.ProtocolError

func ErrorCode(err error) string {
	var luaError *lua.ApiError
	if errors.As(err, &luaError) {
		return CodeLuaError
	}
	return protocol.ErrorCode(err)
}

func protocolError(code string, err error) error {
	if err == nil {
		return nil
	}
	var coded *ProtocolError
	if errors.As(err, &coded) || ErrorCode(err) != CodeInternalError {
		return err
	}
	return &ProtocolError{Code: code, Err: err}
}

func wrapLuaError(err error) error {
	if err == nil {
		return nil
	}
	var luaError *lua.ApiError
	if errors.As(err, &luaError) {
		return &ProtocolError{Code: CodeLuaError, Err: err}
	}
	return err
}

type AgentRequest = transport.AgentRequest

func ServeAgent(path string, requests chan<- AgentRequest, done <-chan struct{}) (func(), error) {
	return transport.ServeAgent(path, requests, done)
}

func (r *Runtime) AgentReply(data []byte) []byte {
	request, e := protocol.DecodeRequest(data)
	if e != nil {
		return replyJSON(nil, e)
	}
	switch request.Method {
	case "snapshot":
		snapshot, e := r.Snapshot()
		return replyJSON(json.RawMessage(snapshot), e)
	case "apply":
		e := r.ApplyJSON(request.Packet)
		r.ReconcileFocus()
		return replyJSON(map[string]any{"revision": r.Revision}, e)
	case "message":
		if r.isClosed() {
			return replyJSON(nil, errors.New("runtime closed"))
		}
		e := r.Action(request.Action, request.Payload)
		return replyJSON(map[string]any{"revision": r.Revision}, protocolError(CodeValidationError, e))
	case "events":
		events := r.Events
		r.Events = nil
		if events == nil {
			events = []HostEvent{}
		}
		return replyJSON(events, nil)
	default:
		return replyJSON(nil, protocolError(CodeUnknownCommand, errors.New("unknown method")))
	}
}

func ReplyError(e error) []byte {
	return protocol.ReplyError(e)
}

func ReplyRevision(revision uint64) []byte {
	return protocol.ReplyRevision(revision)
}

func replyJSON(result any, e error) []byte {
	return protocol.ReplyJSON(result, wrapLuaError(e))
}

func (r *Runtime) ApplyJSON(data []byte) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.ViewFunc != nil {
		return protocolError(CodeValidationError, errors.New("apply is not supported in reactive ViewFunc mode"))
	}
	packet, err := protocol.DecodeApplyPacket(data)
	if err != nil {
		return err
	}
	if packet.Revision != r.Revision {
		return protocolError(CodeRevisionConflict, fmt.Errorf("stale revision: have %d", r.Revision))
	}
	if len(packet.Operations) > 256 {
		return protocolError(CodeValidationError, errors.New("too many operations"))
	}
	ops := make([]Operation, 0, len(packet.Operations))
	for i, p := range packet.Operations {
		switch p.Op {
		case "patch":
			ops = append(ops, Operation{ID: p.ID, Props: p.Props})
		case "replace":
			var tree NodeJSON
			if err := protocol.StrictJSON(p.Tree, &tree); err != nil {
				return fmt.Errorf("operations[%d].tree: %w", i+1, err)
			}
			ops = append(ops, Operation{ID: p.ID, Replace: true, Tree: widgets.NodeFromCore(tree.ToNode())})
		default:
			return protocolError(CodeValidationError, fmt.Errorf("operations[%d]: unknown operation %q", i+1, p.Op))
		}
	}
	r.Staged = ops
	return protocolError(CodeValidationError, r.Commit())
}

type NodeJSON = protocol.NodeJSON

func (r *Runtime) Snapshot() ([]byte, error) {
	layoutValid := r.layoutValid && r.lastLayoutRev == r.Revision && r.lastScrollDigest == r.scrollDigest()
	items := []protocol.SnapshotItem{}
	var walk func(*Node, bool)
	walk = func(n *Node, ancestorHidden bool) {
		if n == nil {
			return
		}
		hidden := ancestorHidden || flag(n, "hidden")
		vis := !hidden && (!layoutValid || (n.Clip.W > 0 && n.Clip.H > 0))
		i := protocol.SnapshotItem{
			ID:        n.ID,
			Type:      n.Type,
			Bounds:    n.Rect,
			Visible:   vis,
			Enabled:   !flag(n, "disabled"),
			Focusable: focusable(n),
		}
		for _, c := range n.Children {
			i.Children = append(i.Children, c.ID)
		}
		items = append(items, i)
		for _, c := range n.Children {
			walk(c, hidden)
		}
	}
	walk(r.Root, false)
	return protocol.EncodeSnapshot(r.Revision, layoutValid, r.Focus, items)
}
