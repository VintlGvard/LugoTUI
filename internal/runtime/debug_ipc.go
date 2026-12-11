package runtime

import (
	"errors"

	"github.com/VintlGvard/LugoTUI/internal/protocol"
)

func (r *Runtime) EnableIPCDebug() {
	if r.devTools == nil {
		r.devTools = &devTools{}
	}
	r.devTools.ipcDebug = true
	if r.devTools.telemetry == nil {
		r.devTools.telemetry = &devTelemetry{}
	}
}

type devMetricsReply struct {
	ProtocolVersion int        `json:"protocol_version"`
	Revision        uint64     `json:"revision"`
	Frame           *devFrame  `json:"frame"`
	Events          []devEvent `json:"events"`
}

func (r *Runtime) inspectMetrics(data []byte) []byte {
	var request struct {
		Method string `json:"method"`
	}
	if err := protocol.StrictJSON(data, &request); err != nil {
		return protocol.ReplyJSON(nil, protocol.Wrap(protocol.CodeValidationError, errors.New("inspect_metrics takes no arguments")))
	}
	d := r.devTools.telemetry
	result := devMetricsReply{ProtocolVersion: protocol.Version, Revision: r.Revision, Events: d.recent()}
	if d.frame.Sequence != 0 {
		result.Frame = &d.frame
	}
	return protocol.ReplyJSON(result, nil)
}
