package runtime

import (
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/render"
	"github.com/gdamore/tcell/v2"
)

const devEventLimit = 64

type devFrame struct {
	Sequence   uint64 `json:"sequence"`
	LayoutUs   int64  `json:"layoutUs"`
	PaintUs    int64  `json:"paintUs"`
	FlushUs    int64  `json:"flushUs"`
	DirtyCells int    `json:"dirtyCells"`
	NodeCount  int    `json:"nodeCount"`
}

type devEvent struct {
	Sequence uint64 `json:"sequence"`
	Kind     string `json:"kind"`
	Source   string `json:"source"`
	Status   string `json:"status"`
}

type devTelemetry struct {
	frame  devFrame
	events [devEventLimit]devEvent
	next   uint64
}

func (r *Runtime) devCapture() *devTelemetry {
	if r.devTools == nil {
		return nil
	}
	return r.devTools.telemetry
}

func (r *Runtime) drawInspected(s tcell.Screen, diagnostic string, telemetry *devTelemetry) {
	if r.cellBuf == nil {
		r.cellBuf = &render.CellBuffer{}
	}
	var overlay render.OverlayPainter
	if r.DevToolsOpen() {
		overlay = r.drawDevTools
	}
	metrics := r.cellBuf.InspectFrame(overlay, func() { r.drawScreen(s, diagnostic) })
	telemetry.recordFrame(metrics, r.devNodeCount())
}

func (d *devTelemetry) recordFrame(metrics render.FrameMetrics, nodes int) {
	d.frame = devFrame{
		Sequence: d.frame.Sequence + 1, NodeCount: nodes, DirtyCells: metrics.DirtyCells,
		LayoutUs: metrics.Layout.Microseconds(), PaintUs: metrics.Paint.Microseconds(), FlushUs: metrics.Flush.Microseconds(),
	}
}

func (d *devTelemetry) record(kind, source, status string) {
	d.events[d.next%devEventLimit] = devEvent{Sequence: d.next + 1, Kind: kind, Source: source, Status: status}
	d.next++
}

func (d *devTelemetry) recent() []devEvent {
	count := int(min(d.next, devEventLimit))
	result := make([]devEvent, count)
	for i := range result {
		result[i] = d.events[(d.next-uint64(count)+uint64(i))%devEventLimit]
	}
	return result
}

func (d *devTelemetry) eventLines() []string {
	if d.next == 0 {
		return []string{"No commands or host events yet"}
	}
	count := int(min(d.next, devEventLimit))
	result := make([]string, count)
	for i := range result {
		e := d.events[(d.next-1-uint64(i))%devEventLimit]
		result[i] = fmt.Sprintf("%d %s %s %s", e.Sequence, e.Kind, e.Source, e.Status)
	}
	return result
}

func (d *devTelemetry) recordCommand(origin string, err error) {
	source := "other"
	switch origin {
	case core.OriginProgram, core.OriginKeymap, core.OriginHelp, core.OriginWidget, core.OriginFocus, core.OriginIPC, core.OriginTask, core.OriginHost:
		source = origin
	case "":
		source = core.OriginProgram
	}
	status := "ok"
	if err == ErrQuit {
		status = "quit"
	} else if err != nil {
		status = "error"
	}
	d.record("command", source, status)
}

func (d *devTelemetry) recordHost(action string) {
	source := "app"
	switch action {
	case "__title", "__mouse_mode", "__alt_screen":
		source = "terminal"
	}
	d.record("host", source, "committed")
}
