package render

import "time"

type OverlayPainter func(*CellBuffer, int, int)

type FrameMetrics struct {
	Layout, Paint, Flush time.Duration
	DirtyCells           int
}

type frameInspection struct {
	metrics FrameMetrics
	overlay OverlayPainter
	started time.Time
}

func (cb *CellBuffer) InspectFrame(overlay OverlayPainter, draw func()) FrameMetrics {
	probe := frameInspection{overlay: overlay, started: time.Now()}
	cb.inspection = &probe
	defer func() { cb.inspection = nil }()
	draw()
	return probe.metrics
}

func (p *frameInspection) beginPaint() {
	now := time.Now()
	p.metrics.Layout += now.Sub(p.started)
	p.started = now
}

func (p *frameInspection) beginFlush(cb *CellBuffer) {
	now := time.Now()
	p.metrics.Paint += now.Sub(p.started)
	p.started = now
	p.metrics.DirtyCells += cb.countDirtyCells()
}

func (p *frameInspection) endFlush() {
	now := time.Now()
	p.metrics.Flush += now.Sub(p.started)
	p.started = now
}

func (cb *CellBuffer) countDirtyCells() int {
	if cb.forceAll {
		return len(cb.back)
	}
	count := 0
	for y := 0; y < cb.h; y++ {
		if !hasRowBit(cb.rowTouched, y) && !hasRowBit(cb.prevRowNonEmpty, y) {
			continue
		}
		start := y * cb.w
		front := cb.front[start : start+cb.w]
		for x, back := range cb.back[start : start+cb.w] {
			if back != front[x] {
				count++
			}
		}
	}
	return count
}
