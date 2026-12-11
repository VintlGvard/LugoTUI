package runtime

import (
	"errors"
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type scrollRequest struct {
	id     string
	intent state.ScrollIntent
}

func (r *Runtime) ScrollTo(id string, offset ...int) error {
	switch len(offset) {
	case 1:
		return r.requestScroll(id, state.ScrollIntent{Y: offset[0]})
	case 2:
		return r.requestScroll(id, state.ScrollIntent{X: offset[0], Y: offset[1], SetX: true})
	default:
		return errors.New("scroll_to expects y or x, y")
	}
}

func (r *Runtime) ScrollToBottom(id string) error {
	return r.requestScroll(id, state.ScrollIntent{Bottom: true})
}

func (r *Runtime) ScrollToIndex(id string, index int) error {
	if index < 0 || index >= core.MaxVirtualItems {
		return errors.New("virtual list index out of range")
	}
	return r.requestScroll(id, state.ScrollIntent{ItemIndex: index + 1})
}

func (r *Runtime) IsAtBottom(id string) bool {
	if r.isClosed() {
		return false
	}
	st := r.State[id]
	return st != nil && st.ScrollBox != nil && st.ScrollBox.Measured && st.Scroll == st.ScrollBox.MaxY
}

func (r *Runtime) luaIsAtBottom(id string) (bool, error) {
	if !widgets.ScrollTarget(r.Nodes[id]) || r.State[id] == nil {
		return false, invalidScrollTarget(id)
	}
	return r.IsAtBottom(id), nil
}

func invalidScrollTarget(id string) error {
	return fmt.Errorf("scroll target %q is not a scroll container", id)
}

func (r *Runtime) requestScroll(id string, intent state.ScrollIntent) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if id == "" || len(id) > core.MaxIDBytes {
		return errors.New("invalid scroll target ID")
	}
	request := scrollRequest{id, intent}
	if r.inAction {
		if len(r.stagedScroll) >= core.MaxNodes {
			return errors.New("too many scroll intents")
		}
		r.stagedScroll = append(r.stagedScroll, request)
		return nil
	}
	return r.applyScrollRequest(request)
}

func (r *Runtime) applyScrollRequest(request scrollRequest) error {
	node, st := r.Nodes[request.id], r.State[request.id]
	if !widgets.ScrollTarget(node) || st == nil {
		return invalidScrollTarget(request.id)
	}
	if index := request.intent.ItemIndex; index > 0 {
		if node.Type != "virtual_list" {
			return fmt.Errorf("scroll target %q is not a virtual list", request.id)
		}
		_, count, err := widgets.VirtualItems(node, r.Data)
		if err != nil {
			return err
		}
		if index > count {
			return fmt.Errorf("virtual list %q index out of range", request.id)
		}
	}
	if r.inAction {
		st = state.CloneWidgetState(st)
		r.State[request.id] = st
	}
	if st.ScrollBox == nil {
		st.ScrollBox = &state.ScrollState{}
	}
	intent := request.intent
	if prior := st.ScrollBox.Pending; !intent.SetX && prior != nil && prior.SetX {
		intent.X, intent.SetX = prior.X, true
	}
	st.ScrollBox.Pending = &intent
	if node.Type != "virtual_list" {
		r.layoutValid = false
	}
	return nil
}
