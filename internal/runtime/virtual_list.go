package runtime

import (
	"context"
	"fmt"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/virtual"
	glua "github.com/yuin/gopher-lua"
)

func validItemRenderer(raw any) bool {
	switch v := raw.(type) {
	case *widgets.ItemRenderer:
		return v != nil && v.Render != nil
	case *glua.LFunction:
		return v != nil
	default:
		return false
	}
}

func (r *Runtime) refreshVirtualInput() {
	if !r.hasVirtualLists || !r.layoutSizeKnown || r.inAction {
		return
	}
	if !r.layoutValid || r.lastScrollDigest != r.scrollDigest() {
		r.placeLayout(r.layoutViewport())
	}
	r.prepareVirtualLists()
}

func (r *Runtime) prepareVirtualLists() string {
	if !r.hasVirtualLists || !r.layoutValid || r.inAction || r.inRender {
		return ""
	}
	r.inRender = true
	var luaContext context.Context
	var cancel context.CancelFunc
	defer func() {
		if cancel != nil {
			cancel()
		}
		r.inRender = false
	}()
	if r.treeIndex == nil {
		r.treeIndex = indexCommittedTree(r.Root, len(r.Nodes))
	}
	available := virtual.Budget{
		Nodes: core.MaxNodes - len(r.Nodes) - r.treeIndex.anonymous,
		Bytes: core.MaxText - r.treeIndex.textBytes,
	}
	var diagnostic string
	var visit func(*widgets.Node, bool)
	visit = func(n *widgets.Node, visible bool) {
		if n == nil {
			return
		}
		visible = visible && !widgets.Hidden(n)
		if n.Type == "virtual_list" {
			s := r.State[n.ID]
			if s == nil {
				return
			}
			if !visible || n.Clip.W == 0 || n.Clip.H == 0 {
				virtual.Evict(s)
				return
			}
			var renderer virtual.RenderItem
			switch f := n.InlineActions[widgets.RenderItemKey].(type) {
			case *widgets.ItemRenderer:
				renderer = func(i, width int, _ any) (*widgets.Node, error) { return f.Render(i, width), nil }
			case *glua.LFunction:
				renderer = func(i, width int, item any) (*widgets.Node, error) {
					if luaContext == nil {
						luaContext, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
					}
					return scriptlua.CallItemTemplate(luaContext, r.L, f, i+1, width, item, r.luaStyles)
				}
			}
			used, err := virtual.Prepare(n, s, r.Data, renderer, available)
			available.Nodes -= used.Nodes
			available.Bytes -= used.Bytes
			if err != nil && diagnostic == "" {
				diagnostic = fmt.Sprintf("virtual list %q: %v", n.ID, err)
			}
			return
		}
		for _, child := range n.Children {
			visit(child, visible)
		}
	}
	visit(r.Root, true)
	return diagnostic
}
