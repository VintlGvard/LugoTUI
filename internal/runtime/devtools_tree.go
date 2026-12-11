package runtime

import (
	"fmt"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

const (
	devTreeLimit  = 512
	devStackLimit = 32
)

func walkDevTree(n *widgets.Node, limit int, visit func(*widgets.Node, int, int, bool)) int {
	count := 0
	var walk func(*widgets.Node, int, bool)
	walk = func(n *widgets.Node, depth int, hidden bool) {
		if n == nil || depth > core.MaxDepth || count >= limit {
			return
		}
		hidden = hidden || widgets.Hidden(n)
		if visit != nil {
			visit(n, count, depth, hidden)
		}
		count++
		for _, child := range n.Children {
			if count >= limit {
				break
			}
			walk(child, depth+1, hidden)
		}
	}
	walk(n, 0, false)
	return count
}

func (r *Runtime) devNodeCount() int {
	if r.treeIndex != nil {
		return len(r.Nodes) + r.treeIndex.anonymous
	}
	return walkDevTree(r.Root, core.MaxNodes, nil)
}

func devNodeLabel(n *widgets.Node) string {
	if n == nil {
		return "-"
	}
	if n.ID == "" {
		return n.Type
	}
	return n.Type + "#" + terminal.SanitizeTitle(n.ID)
}

func (r *Runtime) drawDevTree(pane devPane) {
	d := r.devTools
	total := r.devNodeCount()
	capCount := min(total, devTreeLimit)
	d.limit, d.visible = max(0, capCount-1), max(0, pane.rect.H-5)
	d.selected = min(d.selected, d.limit)
	start := min(max(0, d.selected-d.visible/2), max(0, capCount-d.visible))
	var selected *widgets.Node
	var hidden bool
	walkDevTree(r.Root, d.selected+1, func(n *widgets.Node, index, _ int, isHidden bool) {
		if index == d.selected {
			selected, hidden = n, isHidden
			if !hidden {
				if n.Rect != n.Clip {
					pane.cb.Outline(n.Rect, false)
				}
				pane.cb.Outline(n.Clip, true)
			}
		}
	})
	terminal.Fill(pane.cb, pane.rect, pane.style)
	pane.put(0, "DevTools | Tree | Tab/Esc", true)
	if selected == nil {
		pane.put(1, "No committed tree", false)
		return
	}
	suffix := ""
	if total > capCount {
		suffix = fmt.Sprintf(" (first %d)", capCount)
	}
	pane.put(1, fmt.Sprintf("Node %d/%d%s", d.selected+1, total, suffix), false)
	pane.put(2, devRect("Rect", selected.Rect), false)
	pane.put(3, devRect("Clip", selected.Clip), false)
	if st := r.State[selected.ID]; st != nil && st.ScrollBox != nil && st.ScrollBox.Measured {
		pane.put(4, fmt.Sprintf("Scroll x=%d/%d y=%d/%d", st.ScrollX, st.ScrollBox.MaxX, st.Scroll, st.ScrollBox.MaxY), false)
	} else if hidden {
		pane.put(4, "Hidden", false)
	} else {
		pane.put(4, "Up/Down select | Rect underline", false)
	}
	walkDevTree(r.Root, min(capCount, start+d.visible), func(n *widgets.Node, index, depth int, isHidden bool) {
		if index < start || index >= start+d.visible {
			return
		}
		mark := "  "
		if index == d.selected {
			mark = "> "
		}
		label := mark + strings.Repeat(" ", min(depth*2, 12)) + devNodeLabel(n)
		if isHidden {
			label += " (hidden)"
		}
		pane.put(5+index-start, label, index == d.selected)
	})
}

func devRect(label string, rect core.Rect) string {
	return fmt.Sprintf("%s %d,%d %dx%d", label, rect.X, rect.Y, rect.W, rect.H)
}

func (r *Runtime) drawDevRuntime(pane devPane, w, h int) {
	d := r.devTools
	pane.put(0, "DevTools | Runtime | Tab/Esc", true)
	lines := []string{
		fmt.Sprintf("Viewport %dx%d (terminal %dx%d)", w, h, r.screenSize.w, r.screenSize.h),
		"Focus: " + devLabel(r.Focus),
		"Pending chord: " + devLabel(r.PendingChord()),
		"Focus scopes (base to top)",
	}
	for i, frame := range r.focusStack[:min(len(r.focusStack), devStackLimit)] {
		typ := frame.ScopeType
		if i == 0 {
			typ = "base"
		}
		lines = append(lines, fmt.Sprintf("  %s %s -> %s (L%d Z%g)", typ,
			devLabel(frame.ScopeID), devLabel(frame.LastFocus), frame.Layer, frame.ZIndex))
	}
	if len(r.focusStack) > devStackLimit {
		lines = append(lines, "  ... more scopes")
	}
	lines = append(lines, "Overlays (paint order)")
	if idx := r.overlayIndex; idx != nil {
		active := idx.ActiveModal()
		for _, entry := range idx.Entries[:min(len(idx.Entries), devStackLimit)] {
			lines = append(lines, fmt.Sprintf("  %s (L%d Z%g)", devNodeLabel(entry.Node), entry.Layer, entry.ZIndex))
		}
		if len(idx.Entries) > devStackLimit {
			lines = append(lines, "  ... more overlays")
		}
		lines = append(lines, "Active modal: "+devNodeLabel(active))
	}
	if frame := d.telemetry.frame; frame.Sequence != 0 {
		lines = append(lines,
			fmt.Sprintf("Frame %d (last completed draw)", frame.Sequence),
			fmt.Sprintf("Layout %dus | Paint %dus", frame.LayoutUs, frame.PaintUs),
			fmt.Sprintf("Flush %dus | Dirty %d | Nodes %d", frame.FlushUs, frame.DirtyCells, frame.NodeCount),
		)
	} else {
		lines = append(lines, "No frame sample yet")
	}
	d.drawLines(pane, lines)
}

func (d *devTools) drawLines(pane devPane, lines []string) {
	d.visible = max(1, pane.rect.H-1)
	d.limit = max(0, len(lines)-d.visible)
	d.offset = min(d.offset, d.limit)
	for i, label := range lines[d.offset:min(len(lines), d.offset+d.visible)] {
		pane.put(i+1, label, false)
	}
}

func devLabel(label string) string {
	if label == "" {
		return "-"
	}
	return terminal.SanitizeTitle(label)
}
