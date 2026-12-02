package protocol

import (
	"encoding/json"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func FuzzDecodeRequest(f *testing.F) {
	f.Add([]byte(`{"method":"snapshot"}`))
	f.Add([]byte(`{"method":"action","action":"inc","payload":{"step":1}}`))
	f.Add([]byte(`{"method":"apply","packet":{"revision":1,"operations":[{"op":"set","id":"lbl","props":{"text":"ok"}}]}}`))
	f.Add([]byte(`{"method":"snapshot","unknown":1}`))
	f.Add([]byte(`{} {}`))
	f.Add([]byte(`{`))

	f.Fuzz(func(t *testing.T, data []byte) {
		req, err := DecodeRequest(data)
		if err != nil {
			if code := ErrorCode(err); code == "" {
				t.Fatalf("empty error code for error %v", err)
			}
			return
		}
		if len(data) > core.MaxText {
			t.Fatalf("expected oversized payload rejection (%d bytes)", len(data))
		}
		if req.Method == "" && len(req.Packet) == 0 && req.Action == "" && req.Payload == nil {
			var probe map[string]any
			if jerr := json.Unmarshal(data, &probe); jerr != nil {
				t.Fatalf("DecodeRequest succeeded where json.Unmarshal failed: %v", jerr)
			}
		}
	})
}

func FuzzDecodeApplyPacket(f *testing.F) {
	f.Add([]byte(`{"revision":0,"operations":[]}`))
	f.Add([]byte(`{"revision":2,"operations":[{"op":"patch","id":"btn","props":{"label":"Save"}}]}`))
	f.Add([]byte(`{"revision":3,"operations":[{"op":"replace","tree":{"type":"text","id":"t","props":{"text":"hi"}}}]}`))
	f.Add([]byte(`{"revision":"bad"}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		packet, err := DecodeApplyPacket(data)
		if err != nil {
			if ErrorCode(err) == "" {
				t.Fatalf("expected error code for %v", err)
			}
			return
		}
		if len(data) > core.MaxText {
			t.Fatalf("accepted packet > MaxText (%d bytes)", len(data))
		}
		_ = packet.Revision
		for _, op := range packet.Operations {
			if len(op.Tree) > 0 {
				var nj NodeJSON
				if err := json.Unmarshal(op.Tree, &nj); err == nil {
					_ = core.CheckTreeShape(nj.ToNode())
				}
			}
		}
	})
}

func FuzzNodeJSONToNode(f *testing.F) {
	f.Add([]byte(`{"type":"box","id":"root","props":{"padding":[1,2]},"children":[{"type":"text","id":"t1","props":{"text":"hello"}}]}`))
	f.Add([]byte(`{"type":"","children":[{}]}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		var nj NodeJSON
		if err := json.Unmarshal(data, &nj); err != nil {
			return
		}
		node := nj.ToNode()
		if node == nil || node.Props == nil {
			t.Fatal("ToNode must initialize non-nil node and Props")
		}
		_ = core.CheckTreeShape(node)
	})
}
