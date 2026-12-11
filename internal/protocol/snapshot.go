package protocol

import (
	"encoding/json"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

const Version = 1

type SnapshotItem struct {
	ID, Type                    string
	Bounds                      core.Rect
	Visible, Enabled, Focusable bool
	Children                    []string
}

type SnapshotPayload struct {
	ProtocolVersion int `json:"protocol_version"`
	Revision        uint64
	LayoutValid     bool
	Focus           string
	Nodes           []SnapshotItem
}

func EncodeSnapshot(revision uint64, layoutValid bool, focus string, items []SnapshotItem) ([]byte, error) {
	if items == nil {
		items = []SnapshotItem{}
	}
	return json.Marshal(SnapshotPayload{
		ProtocolVersion: Version,
		Revision:        revision,
		LayoutValid:     layoutValid,
		Focus:           focus,
		Nodes:           items,
	})
}
