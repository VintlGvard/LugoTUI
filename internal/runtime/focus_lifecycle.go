package runtime

import (
	"errors"
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

const maxFocusTransitions = 8

type focusTracker struct {
	id    string
	epoch uint64
}

type focusLifecycle struct {
	observed   focusTracker
	mountEpoch uint64
	hasEvents  bool
	hasAuto    bool
}

func (r *Runtime) reconcileTreeFocus(prev *Runtime) {
	r.ReconcileFocus()
	if !r.inAction {
		r.reconcileFocusMounts(prev)
	}
}

func (r *Runtime) reconcileFocusMounts(prev *Runtime) {
	observed := r.focusLifecycle.observed
	if observed.id != "" && observed.epoch == r.focusLifecycle.mountEpoch {
		next := r.Nodes[observed.id]
		if prev == nil || prev.Nodes[observed.id] == nil || next == nil ||
			prev.Nodes[observed.id].Type != next.Type || !isNodeVisible(r.Root, next) {
			r.focusLifecycle.mountEpoch++
		}
	}
	if !r.focusLifecycle.hasAuto {
		return
	}
	overlays := r.OverlayIndex()
	var previouslyVisible map[string]bool
	for node := range widgets.VisibleNodes(overlays.ActiveScope()) {
		if !widgets.Flag(node, "auto_focus") || !widgets.Focusable(node) {
			continue
		}
		if prev != nil {
			if previouslyVisible == nil {
				previouslyVisible = make(map[string]bool)
				for old := range widgets.VisibleNodes(prev.Root) {
					previouslyVisible[old.ID] = true
				}
			}
			if previouslyVisible[node.ID] && prev.Nodes[node.ID].Type == node.Type {
				continue
			}
		}
		if !overlays.InScope(node) {
			continue
		}
		r.Focus = node.ID
		r.syncFocusStackEntry(r.modalID, node.ID)
		return
	}
}

func (r *Runtime) focusEvent(fn func() error) error {
	if r == nil || r.inAction || r.inRender {
		return fn()
	}
	r.focusEventDepth++
	defer func() { r.focusEventDepth-- }()
	before := r.currentFocus()
	err := fn()
	if r.focusEventDepth != 1 || r.isClosed() || errors.Is(err, ErrQuit) ||
		(err != nil && before == r.currentFocus()) {
		return err
	}
	focusErr := r.flushFocusEvents()
	if err == nil {
		return focusErr
	}
	if focusErr == nil {
		return err
	}
	return errors.Join(err, focusErr)
}

func (r *Runtime) FlushFocusEvents() error {
	if r.isClosed() || r.inAction || r.inRender || r.focusEventDepth != 0 {
		return nil
	}
	return r.focusEvent(func() error { return nil })
}

func (r *Runtime) currentFocus() focusTracker {
	if r.Focus == "" {
		return focusTracker{}
	}
	return focusTracker{id: r.Focus, epoch: r.focusLifecycle.mountEpoch}
}

func (r *Runtime) flushFocusEvents() error {
	if !r.focusLifecycle.hasEvents {
		r.focusLifecycle.observed = focusTracker{}
		return nil
	}
	var eventErr error
	for range maxFocusTransitions {
		old := r.focusLifecycle.observed
		if old == r.currentFocus() {
			return eventErr
		}
		r.focusLifecycle.observed = focusTracker{}
		if old.id != "" && old.epoch == r.focusLifecycle.mountEpoch {
			eventErr = errors.Join(eventErr, r.dispatchFocusEvent(old.id, "on_blur"))
			if errors.Is(eventErr, ErrQuit) {
				return eventErr
			}
		}
		next := r.currentFocus()
		r.focusLifecycle.observed = next
		eventErr = errors.Join(eventErr, r.dispatchFocusEvent(next.id, "on_focus"))
		if errors.Is(eventErr, ErrQuit) {
			return eventErr
		}
	}
	if r.focusLifecycle.observed != r.currentFocus() {
		r.focusLifecycle.observed = r.currentFocus()
		return errors.Join(eventErr, fmt.Errorf("focus events exceeded %d transitions", maxFocusTransitions))
	}
	return eventErr
}

func (r *Runtime) dispatchFocusEvent(id, event string) error {
	node := r.Nodes[id]
	action := widgets.Str(node, event, "")
	if action == "" {
		return nil
	}
	err := r.DispatchCommand(core.Command{
		ID: action, Origin: core.OriginFocus, NodeID: id, Focus: r.Focus,
		Payload: map[string]any{"id": id, "focus": r.Focus},
	})
	if err != nil {
		return fmt.Errorf("%s %q: %w", event, id, err)
	}
	return nil
}
