package collections

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func handleTreeKey(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, e *tcell.EventKey) (bool, error) {
	if CapturesFilterKey(ctx, n, e) {
		if e.Key() == tcell.KeyEnter {
			c.Editing = false
			return true, nil
		}
		if e.Key() == tcell.KeyEscape {
			c.Editing = false
		}
		query, err := editFilterQuery(c.Query, e)
		if err == nil {
			setTreeQuery(ctx, n, s, c, query)
		}
		return true, err
	}
	if widgets.Flag(n, "filterable") && e.Key() == tcell.KeyRune && e.Rune() == '/' {
		c.Editing = true
		return true, nil
	}
	p := treeItems(ctx, n, c)
	p.restore(s, c)
	page := VisiblePage(n, treeBody(n, widgets.ContentRect(n)), 1)
	if target, step, ok := moveChoice(e, s.Selected, len(p.items), page, true); ok {
		return true, selectTreeNode(ctx, n, s, c, p, p.nearest(target, step), false)
	}
	if e.Key() == tcell.KeyEnter {
		return true, activateTreeNode(ctx, n, p, s.Selected)
	}
	return navigateTreeBranch(ctx, n, s, c, p, e)
}

func navigateTreeBranch(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, p *treeProjection, e *tcell.EventKey) (bool, error) {
	index := s.Selected
	switch e.Key() {
	case tcell.KeyLeft, tcell.KeyRight:
		if !p.selectable(index) {
			return true, nil
		}
		if e.Key() == tcell.KeyRight {
			if p.hasChild(index) {
				return true, selectTreeNode(ctx, n, s, c, p, index+1, false)
			}
			return true, changeTreeExpansion(ctx, n, c, p, index, true)
		}
		if treeExpanded(c, p.items[index]) && !p.filterOpen(index) {
			return true, changeTreeExpansion(ctx, n, c, p, index, false)
		}
		return true, selectTreeNode(ctx, n, s, c, p, p.parent(index), false)
	case tcell.KeyRune:
		if !p.selectable(index) || !p.items[index].Branch || p.filterOpen(index) {
			return false, nil
		}
		open := treeExpanded(c, p.items[index])
		switch e.Rune() {
		case 'h':
			if open {
				return true, changeTreeExpansion(ctx, n, c, p, index, false)
			}
		case 'l':
			if !open {
				return true, changeTreeExpansion(ctx, n, c, p, index, true)
			}
		case ' ':
			return true, changeTreeExpansion(ctx, n, c, p, index, !open)
		}
	}
	return false, nil
}

func changeTreeExpansion(ctx *widgets.Context, n *widgets.Node, c *state.CollectionState, p *treeProjection, index int, expanded bool) error {
	it := p.items[index]
	if !it.Branch || p.filterOpen(index) || treeExpanded(c, it) == expanded {
		return nil
	}
	if action := widgets.Str(n, "on_expand", ""); action != "" && expanded && treeNeedsChildren(it) {
		if err := ctx.Dispatch(core.OriginWidget, n.ID, action, choicePayload(n, it, it.Value)); err != nil {
			return err
		}
		if ctx.Nodes != nil {
			n = ctx.Nodes[n.ID]
			if n == nil || n.Type != "tree" {
				return nil
			}
			_, c = State(ctx, n)
			p = treeItems(ctx, n, c)
		}
	}
	p.setExpanded(c, it.ID, expanded)
	return nil
}

func handleTreeMouse(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, e *tcell.EventMouse) (bool, error) {
	cr := widgets.ContentRect(n)
	body := treeBody(n, cr)
	x, y := e.Position()
	p := treeItems(ctx, n, c)
	p.restore(s, c)
	switch e.Buttons() {
	case tcell.WheelUp:
		return true, selectTreeNode(ctx, n, s, c, p, p.nearest(s.Selected-1, -1), false)
	case tcell.WheelDown:
		return true, selectTreeNode(ctx, n, s, c, p, p.nearest(s.Selected+1, 1), false)
	case tcell.WheelLeft:
		return navigateTreeBranch(ctx, n, s, c, p, tcell.NewEventKey(tcell.KeyLeft, 0, 0))
	case tcell.WheelRight:
		return navigateTreeBranch(ctx, n, s, c, p, tcell.NewEventKey(tcell.KeyRight, 0, 0))
	}
	if e.Buttons()&tcell.Button1 == 0 || x < cr.X || x >= cr.X+cr.W {
		return true, nil
	}
	if y >= cr.Y && y < body.Y {
		c.Editing = true
		return true, nil
	}
	page := VisiblePage(n, body, 1)
	row := y - body.Y
	if row < 0 || row >= min(body.H, page) {
		return true, nil
	}
	revealChoice(s, len(p.items), page)
	index := s.Scroll + row
	if !p.selectable(index) {
		return true, nil
	}
	c.Editing = false
	if it := p.items[index]; it.Branch && x-body.X < treeGutter(n).width(it.Depth) {
		old := saveChoice(s, c)
		p.choose(s, c, index)
		if err := changeTreeExpansion(ctx, n, c, p, index, !treeExpanded(c, it)); err != nil {
			old.restore(ctx, n.ID)
			return true, err
		}
		clearTreeFilterBase(ctx, n.ID)
		return true, nil
	}
	return true, selectTreeNode(ctx, n, s, c, p, index, true)
}

func selectTreeNode(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, p *treeProjection, index int, activate bool) error {
	if !p.selectable(index) {
		return nil
	}
	old := saveChoice(s, c)
	p.choose(s, c, index)
	if action := widgets.Str(n, "on_change", ""); action != "" && old.selected != index {
		it := p.items[index]
		if err := ctx.Dispatch(core.OriginWidget, n.ID, action, choicePayload(n, it, it.Value)); err != nil {
			old.restore(ctx, n.ID)
			return err
		}
		clearTreeFilterBase(ctx, n.ID)
		if !activate {
			return nil
		}
		n = liveChoiceNode(ctx, n.ID, "tree")
		if n == nil {
			return nil
		}
		_, c = State(ctx, n)
		p = treeItems(ctx, n, c)
		index = p.indexOf(it.ID)
	} else {
		c.TreeBeforeFilterID = ""
	}
	if activate {
		return activateTreeNode(ctx, n, p, index)
	}
	return nil
}

func activateTreeNode(ctx *widgets.Context, n *widgets.Node, p *treeProjection, index int) error {
	if action := widgets.Str(n, "on_select", ""); action != "" && p.selectable(index) {
		it := p.items[index]
		return ctx.Dispatch(core.OriginWidget, n.ID, action, choicePayload(n, it, it.Value))
	}
	return nil
}

func clearTreeFilterBase(ctx *widgets.Context, id string) {
	if s := ctx.State[id]; s != nil && s.Collection != nil {
		s.Collection.TreeBeforeFilterID = ""
	}
}

func setTreeQuery(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, query string) {
	if c.Query == query {
		return
	}
	treeItems(ctx, n, c).restore(s, c)
	if c.Query == "" {
		c.TreeBeforeFilterID = c.ChoiceID
	}
	c.Query = query
	p := treeItems(ctx, n, c)
	if query == "" {
		if c.TreeBeforeFilterID != "" {
			c.ChoiceID, c.HasChoice = c.TreeBeforeFilterID, true
		}
		c.TreeBeforeFilterID = ""
		p.restore(s, c)
	} else if p.hasEnabled {
		p.choose(s, c, matchOrFirst(p.choices, c.ChoiceID))
	} else {
		p.restore(s, c)
	}
	s.Scroll = 0
}
