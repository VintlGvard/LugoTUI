package tuitest

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/tui"
)

func (p *Pilot) Size() (int, int) {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	return p.snapshot.width, p.snapshot.height
}

func (p *Pilot) Line(y int) string {
	p.snapshotMu.RLock()
	snap := p.snapshot
	p.snapshotMu.RUnlock()
	return formatSnapshotLine(snap, y)
}

func formatSnapshotLine(snap frameSnapshot, y int) string {
	if y < 0 || y >= snap.height || snap.width <= 0 {
		return ""
	}
	var b strings.Builder
	rowStart := y * snap.width
	for x := 0; x < snap.width; x++ {
		idx := rowStart + x
		if idx >= len(snap.cells) {
			break
		}
		c := snap.cells[idx]
		if c.Width == 0 {
			continue
		}
		if c.Rune == 0 {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(c.Rune)
		if c.CombText != "" {
			b.WriteString(c.CombText)
		}
	}
	return strings.TrimRight(b.String(), " ")
}

func (p *Pilot) Text() string {
	p.snapshotMu.RLock()
	snap := p.snapshot
	p.snapshotMu.RUnlock()
	if snap.height <= 0 {
		return ""
	}
	lines := make([]string, snap.height)
	for y := 0; y < snap.height; y++ {
		lines[y] = formatSnapshotLine(snap, y)
	}
	return strings.Join(lines, "\n")
}

func (p *Pilot) Cell(x, y int) (CellSnapshot, bool) {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	if x < 0 || y < 0 || x >= p.snapshot.width || y >= p.snapshot.height {
		return CellSnapshot{}, false
	}
	idx := y*p.snapshot.width + x
	if idx < 0 || idx >= len(p.snapshot.cells) {
		return CellSnapshot{}, false
	}
	return p.snapshot.cells[idx], true
}

func (p *Pilot) Focus() string {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	return p.snapshot.focus
}

func (p *Pilot) Hovered() string {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	return p.snapshot.hovered
}

func (p *Pilot) PendingChord() string {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	return p.snapshot.pendingChord
}

func (p *Pilot) Title() string {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	return p.snapshot.title
}

func (p *Pilot) Revision() uint64 {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	return p.snapshot.revision
}

func (p *Pilot) Selection() tui.SelectionState {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	return p.snapshot.selection
}

func (p *Pilot) Bounds(id string) (tui.Rect, bool) {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	ns, ok := p.snapshot.nodes[id]
	return ns.rect, ok
}

func (p *Pilot) Clip(id string) (tui.Rect, bool) {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	ns, ok := p.snapshot.nodes[id]
	return ns.clip, ok
}

func (p *Pilot) Visible(id string) bool {
	p.snapshotMu.RLock()
	defer p.snapshotMu.RUnlock()
	ns, ok := p.snapshot.nodes[id]
	return ok && ns.visible
}
