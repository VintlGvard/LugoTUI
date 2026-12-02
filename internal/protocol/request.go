package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type Request struct {
	Method  string          `json:"method"`
	Packet  json.RawMessage `json:"packet"`
	Action  string          `json:"action"`
	Payload map[string]any  `json:"payload"`
}

type ApplyOp struct {
	Op    string          `json:"op"`
	ID    string          `json:"id"`
	Props map[string]any  `json:"props"`
	Tree  json.RawMessage `json:"tree"`
}

type ApplyPacket struct {
	Revision   uint64    `json:"revision"`
	Operations []ApplyOp `json:"operations"`
}

type NodeJSON struct {
	Type     string         `json:"type"`
	ID       string         `json:"id"`
	Props    map[string]any `json:"props"`
	Children []NodeJSON     `json:"children"`
}

func (j NodeJSON) ToNode() *core.Node {
	n := &core.Node{Type: j.Type, ID: j.ID, Props: j.Props}
	if n.Props == nil {
		n.Props = map[string]any{}
	}
	for _, c := range j.Children {
		n.Children = append(n.Children, c.ToNode())
	}
	return n
}

func StrictJSON(data []byte, target any) error {
	if len(data) > core.MaxText {
		return Wrap(CodeValidationError, errors.New("packet exceeds 1 MiB"))
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if e := d.Decode(new(json.RawMessage)); e != nil {
		return Wrap(CodeInvalidJSON, e)
	}
	if e := d.Decode(new(any)); e != io.EOF {
		return Wrap(CodeInvalidJSON, errors.New("trailing JSON"))
	}
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return Wrap(CodeValidationError, d.Decode(target))
}

func DecodeRequest(data []byte) (Request, error) {
	var req Request
	err := StrictJSON(data, &req)
	return req, err
}

func DecodeApplyPacket(data []byte) (ApplyPacket, error) {
	var packet ApplyPacket
	err := StrictJSON(data, &packet)
	return packet, err
}
