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
	unmounted  focusBlur
	mountEpoch uint64
	hasEvents  bool
	hasAuto    bool
}

type focusBlur struct {
	action   string
	goAction GoActionFunc
}

func (r *Runtime) reconcileTreeFocus(prev *Runtime) {
	if r.needsFocusLayout() && r.layoutSizeKnown {
		if !r.inAction {
			w, h := r.layoutViewport()
			r.placeLayoutWithCache(w, h, nil)
		} else {
			return
		}
	} else if r.hasTabs && !r.inAction {
		r.syncLayoutText()
	}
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
			if prev != nil {
				action := widgets.Str(prev.Nodes[observed.id], "on_blur", "")
				r.focusLifecycle.unmounted = focusBlur{action: action}
				if !prev.hasLuaAction(action) {
					r.focusLifecycle.unmounted.goAction = prev.GoActions[action]
				}
			}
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
	revision := r.Revision
	err := fn()
	if revision != r.Revision {
		r.reconcileTextSelection()
	}
	if r.focusEventDepth != 1 || r.isClosed() || errors.Is(err, ErrQuit) ||
		(err != nil && before == r.currentFocus() && revision == r.Revision) {
		return err
	}
	r.refreshAnchors()
	if err != nil && before == r.currentFocus() {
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
	if !r.focusLifecycle.hasEvents && r.focusLifecycle.unmounted.action == "" {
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
		unmounted := r.focusLifecycle.unmounted
		r.focusLifecycle.unmounted = focusBlur{}
		if unmounted.action != "" {
			eventErr = errors.Join(eventErr, r.dispatchFocusAction(old.id, "on_blur", unmounted.action, unmounted.goAction))
		} else if old.id != "" && old.epoch == r.focusLifecycle.mountEpoch {
			eventErr = errors.Join(eventErr, r.dispatchFocusEvent(old.id, "on_blur"))
		}
		if errors.Is(eventErr, ErrQuit) {
			return eventErr
		}
		r.refreshAnchors()
		next := r.currentFocus()
		r.focusLifecycle.observed = next
		eventErr = errors.Join(eventErr, r.dispatchFocusEvent(next.id, "on_focus"))
		if errors.Is(eventErr, ErrQuit) {
			return eventErr
		}
		r.refreshAnchors()
	}
	if r.focusLifecycle.observed != r.currentFocus() {
		r.focusLifecycle.observed = r.currentFocus()
		r.focusLifecycle.unmounted = focusBlur{}
		return errors.Join(eventErr, fmt.Errorf("focus events exceeded %d transitions", maxFocusTransitions))
	}
	return eventErr
}

func (r *Runtime) dispatchFocusEvent(id, event string) error {
	return r.dispatchFocusAction(id, event, widgets.Str(r.Nodes[id], event, ""), nil)
}

func (r *Runtime) dispatchFocusAction(id, event, action string, captured GoActionFunc) error {
	if action == "" {
		return nil
	}
	cmd := core.Command{
		ID: action, Origin: core.OriginFocus, NodeID: id, Focus: r.Focus,
		Payload: map[string]any{"id": id, "focus": r.Focus},
	}
	err := r.dispatchFocusCommand(cmd, captured)
	if err != nil {
		return fmt.Errorf("%s %q: %w", event, id, err)
	}
	return nil
}

func (r *Runtime) dispatchFocusCommand(cmd core.Command, captured GoActionFunc) error {
	if captured == nil {
		return r.DispatchCommand(cmd)
	}
	if r.CommandGuard != nil {
		if err := r.CommandGuard(cmd); err != nil {
			return err
		}
	}
	return r.transactWithSnapshot(func() error { return captured(r, cmd.Payload) }, nil, !r.privateSlotAction(cmd.ID))
}
