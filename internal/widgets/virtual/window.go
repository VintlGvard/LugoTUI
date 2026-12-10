package virtual

import (
	"errors"
	"fmt"
	"math"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type RenderItem func(index, width int, item any) (*widgets.Node, error)

type Budget struct{ Nodes, Bytes int }

type Row struct {
	Index int
	Node  *widgets.Node
}

type Frame struct {
	Rows []Row
	Body core.Rect
	Err  error
}

type entry struct {
	node        *widgets.Node
	err         error
	size        Budget
	height      int
	frameNumber uint64
}

func cached(s *state.WidgetState) *projection {
	if s == nil || s.Collection == nil {
		return nil
	}
	p, _ := s.Collection.Projection.(*projection)
	return p
}

func VisibleFrame(s *state.WidgetState) *Frame {
	if p := cached(s); p != nil && p.ready {
		return &p.frame
	}
	return nil
}

func Evict(s *state.WidgetState) {
	if p := cached(s); p != nil {
		p.entries = nil
		p.frame.Rows = nil
		p.ready = false
	}
}

func Prepare(n *widgets.Node, s *state.WidgetState, data map[string]any, render RenderItem, available Budget) (Budget, error) {
	items, count, err := widgets.VirtualItems(n, data)
	inputErr := ""
	if err != nil {
		inputErr = err.Error()
	}
	old := cached(s)
	if s.Collection == nil {
		s.Collection = &state.CollectionState{}
	}
	cr := widgets.ContentRect(n)
	cfg := config{
		count: count, width: cr.W, fixedHeight: int(widgets.Num(n, "item_height", 0)),
		estimate: int(widgets.Num(n, "estimate_height", 1)), version: int(widgets.Num(n, "item_version", 0)),
		renderer: n.InlineActions[widgets.RenderItemKey],
	}
	useAutoRail := cr.W > 1 && widgets.Str(n, "show_scrollbar", "") == "auto"
	extent := count * max(cfg.fixedHeight, cfg.estimate)
	sameContent := old != nil && old.count == count && old.version == cfg.version && old.renderer == cfg.renderer &&
		old.estimate == cfg.estimate && old.fixedHeight == cfg.fixedHeight && sameSource(old.items, items)
	keepAutoRail := useAutoRail && sameContent && old.autoRail && old.width == cr.W-1 && old.frame.Body.H == cr.H
	if sameContent && (old.width == cr.W || keepAutoRail) {
		extent = old.index.total()
	}
	n.Cache.Scrollbar = cr.W > 0 && (widgets.Flag(n, "show_scrollbar") || keepAutoRail || useAutoRail && extent > cr.H)
	body := widgets.ChildViewport(n)
	cfg.width = body.W
	p := old
	changed := p == nil || p.config != cfg || p.inputErr != inputErr || !sameSource(p.items, items)
	if changed {
		p = newProjection(old, cfg, items, inputErr)
		s.Collection.Projection = p
		p.reconcileSelection(n, s)
	}
	if p.dataErr != "" {
		err = errors.New(p.dataErr)
	}
	p.autoRail = useAutoRail && n.Cache.Scrollbar
	clip := body.Intersect(n.Clip)
	overscan := int(widgets.Num(n, "overscan", 2))
	intent := (*state.ScrollIntent)(nil)
	if s.ScrollBox != nil {
		intent = s.ScrollBox.Pending
	}
	if !changed && p.ready && p.frame.Body == body && p.clip == clip && p.offset == s.Scroll && p.overscan == overscan &&
		intent == nil && available.Nodes >= p.material.Nodes && available.Bytes >= p.material.Bytes &&
		(!p.limited || available == p.capacity) {
		layout.ApplyLeafScroll(n, s, body, p.index.total(), p.offset)
		return p.material, p.frame.Err
	}
	a, delta := p.scrollAnchor(old, s.Scroll, clip, body, changed)
	follow := layout.FollowsBottom(n, s)
	if intent != nil {
		follow = intent.Bottom
		if intent.ItemIndex > 0 {
			a, delta = anchor{index: min(p.index.count-1, intent.ItemIndex-1)}, 0
		} else {
			limit := layout.ScrollLimit(p.index.total(), body.H)
			a = p.anchorAt(min(limit, max(0, intent.Y)) + delta)
		}
	}
	p.fill(n, s, body, clip, a, delta, overscan, follow, render, available, err)
	if useAutoRail && !n.Cache.Scrollbar && p.index.total() > body.H && clip.W > 1 {
		n.Cache.Scrollbar = true
		body = widgets.ChildViewport(n)
		cfg.width = body.W
		prior := p
		p = newProjection(prior, cfg, items, inputErr)
		p.autoRail = true
		s.Collection.Projection = p
		p.fill(n, s, body, body.Intersect(n.Clip), p.restoreAnchor(a), delta, overscan, follow, render, available, err)
	}
	return p.material, p.frame.Err
}

func (p *projection) scrollAnchor(old *projection, scroll int, clip, body core.Rect, changed bool) (anchor, int) {
	delta := max(0, clip.Y-body.Y)
	if changed && old != nil {
		a := old.anchorAt(scroll + max(0, old.clip.Y-old.frame.Body.Y))
		return p.restoreAnchor(a), delta
	}
	return p.anchorAt(scroll + delta), delta
}

func (p *projection) scrollFor(a anchor, delta, viewport int, follow bool) int {
	limit := layout.ScrollLimit(p.index.total(), viewport)
	if follow {
		return limit
	}
	if a.index < 0 || a.index >= p.index.count {
		return 0
	}
	return min(limit, max(0, p.index.prefix(a.index)+min(a.cell, p.index.height(a.index)-1)-delta))
}

var errWindowBudget = errors.New("virtual list materialized window exceeds node or text budget")

func (p *projection) fill(n *widgets.Node, s *state.WidgetState, body, clip core.Rect, a anchor, delta, overscan int, follow bool, render RenderItem, available Budget, dataErr error) {
	p.frameNumber++
	p.material = Budget{}
	p.capacity, p.limited = available, false
	p.ready = true
	p.frame.Body, p.frame.Err, p.clip, p.overscan = body, dataErr, clip, overscan
	clear(p.frame.Rows)
	p.frame.Rows = p.frame.Rows[:0]
	if p.index.count == 0 || clip.W == 0 || clip.H == 0 {
		clear(p.entries)
		p.offset, p.top = p.scrollFor(a, delta, body.H, follow), a
		layout.ApplyLeafScroll(n, s, body, p.index.total(), p.offset)
		return
	}
	first, end := 0, 0
	for range min(core.MaxNodes, max(0, available.Nodes)) + 1 {
		p.offset = p.scrollFor(a, delta, body.H, follow)
		first, _ = p.index.locate(p.offset + delta)
		last, _ := p.index.locate(p.offset + delta + clip.H - 1)
		end = last + 1
		if !p.fillWindow(first, end, overscan, follow, render, available) {
			break
		}
	}
	p.offset = p.scrollFor(a, delta, body.H, follow)
	first, start := p.index.locate(p.offset + delta)
	last, _ := p.index.locate(p.offset + delta + clip.H - 1)
	end = last + 1
	p.top = p.anchorAt(p.offset + delta)
	layout.ApplyLeafScroll(n, s, body, p.index.total(), p.offset)
	for i := first; i < end; i++ {
		height := p.index.height(i)
		if row := p.entries[i]; row != nil && row.frameNumber == p.frameNumber {
			r := core.Rect{X: body.X, Y: body.Y + start - p.offset, W: body.W, H: height}
			if row.node.Rect.W != r.W || row.node.Rect.H != r.H {
				layout.Place(row.node, r, clip)
			} else if row.node.Rect != r || row.node.Clip != r.Intersect(clip) {
				layout.TranslateScrolled(row.node, clip, row.node.Rect.X-r.X, row.node.Rect.Y-r.Y)
			}
			p.frame.Rows = append(p.frame.Rows, Row{Index: i, Node: row.node})
			if p.frame.Err == nil && row.err != nil {
				p.frame.Err = fmt.Errorf("item %d: %w", i+1, row.err)
			}
		} else {
			p.limited = true
			if p.frame.Err == nil {
				p.frame.Err = errWindowBudget
			}
		}
		start += height
	}
	p.material = Budget{}
	for i, row := range p.entries {
		if i < first-overscan || i >= end+overscan || row.frameNumber != p.frameNumber {
			delete(p.entries, i)
		} else {
			p.material.Nodes += row.size.Nodes
			p.material.Bytes += row.size.Bytes
		}
	}
}

func (p *projection) fillWindow(first, end, overscan int, follow bool, render RenderItem, available Budget) bool {
	for i := first; i < end; i++ {
		at := i
		if follow {
			at = end - 1 - (i - first)
		}
		ok, changed := p.pin(at, render, available)
		if !ok || changed {
			return changed
		}
	}
	for step := 1; step <= overscan; step++ {
		for _, at := range [2]int{first - step, end + step - 1} {
			if at >= 0 && at < p.index.count {
				if _, changed := p.pin(at, render, available); changed {
					return true
				}
			}
		}
	}
	return false
}

func (p *projection) pin(i int, render RenderItem, available Budget) (ok, changed bool) {
	row := p.entries[i]
	if row != nil && row.frameNumber == p.frameNumber {
		return true, false
	}
	if p.material.Nodes >= available.Nodes {
		return false, false
	}
	if row == nil {
		row = p.materialize(i, render, Budget{Nodes: available.Nodes - p.material.Nodes, Bytes: available.Bytes - p.material.Bytes})
		if row == nil {
			return false, false
		}
		if p.entries == nil {
			p.entries = make(map[int]*entry)
		}
		p.entries[i] = row
	}
	if row.size.Nodes > available.Nodes-p.material.Nodes || row.size.Bytes > available.Bytes-p.material.Bytes {
		return false, false
	}
	p.material.Nodes += row.size.Nodes
	p.material.Bytes += row.size.Bytes
	row.frameNumber = p.frameNumber
	if p.index.heights != nil {
		changed = p.index.set(i, row.height)
	}
	return true, changed
}

func (p *projection) materialize(i int, render RenderItem, available Budget) *entry {
	var n *widgets.Node
	var err error
	if render == nil {
		n = widgets.NewNode("text").Text(p.label(i)).Wrap(true)
	} else {
		n, err = render(i, p.width, p.item(i))
	}
	var size Budget
	if err == nil {
		err = validateRow(n, &size, 0)
	}
	if size.Nodes > available.Nodes || size.Bytes > available.Bytes {
		return nil
	}
	if err != nil {
		n = widgets.NewNode("text").Text("Item unavailable")
		size = Budget{Nodes: 1, Bytes: len("Item unavailable")}
		if size.Bytes > available.Bytes {
			return nil
		}
	} else if render != nil {
		n = widgets.CloneNode(n)
	}
	height := p.fixedHeight
	if height == 0 {
		h := layout.Bounded(n, "height", layout.SizeProp(n, "height", -1, layout.MeasuredHeight(n, p.width)), -1)
		height = min(core.MaxVirtualItemHeight, max(1, int(math.Ceil(h))))
	}
	return &entry{node: n, err: err, size: size, height: height}
}

func validateRow(n *widgets.Node, size *Budget, depth int) error {
	if n == nil || depth > 16 || size.Nodes >= 64 {
		return errors.New("virtual list item exceeds its 64-node or depth limit, or is nil")
	}
	switch n.Type {
	case "text", "row", "column", "box", "grid", "panel", "overlay", "custom":
	default:
		return fmt.Errorf("%s is not a passive virtual list item component", n.Type)
	}
	if widgets.Focusable(n) || widgets.HasAnchor(n) || widgets.IsPortalNode(n) || widgets.Flag(n, "modal") ||
		len(n.InlineActions) != 0 || n.RawMouse != nil || n.RawKey != nil || n.PasteFn != nil {
		return errors.New("virtual list item must be passive")
	}
	for key := range n.Props {
		if len(key) > 3 && key[:3] == "on_" || key == "keymap" || key == "bind" || key == "backdrop" {
			return fmt.Errorf("virtual list item cannot use %s", key)
		}
	}
	size.Nodes++
	if err := widgets.ValidateNode(n, &size.Bytes); err != nil {
		return err
	}
	for _, child := range n.Children {
		if err := validateRow(child, size, depth+1); err != nil {
			return err
		}
	}
	return nil
}
