package runtime

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
)

const maxObserverReentryDepth = 16

var ErrObserverReentry = errors.New("observer reentry depth exceeds 16")

type runtimeSnapshot struct {
	rt  Runtime
	lua scriptlua.StateSnapshot
}

func cloneFocusIntent(v *focusIntent) *focusIntent {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func cloneStringPtr(v *string) *string {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func (r *Runtime) takeSnapshot(snapshotLua, cloneWidgetStates bool) (runtimeSnapshot, error) {
	var luaSnap scriptlua.StateSnapshot
	if snapshotLua {
		var err error
		luaSnap, err = r.snapshotLua()
		if err != nil {
			return runtimeSnapshot{}, err
		}
	}
	snap := *r
	if cloneWidgetStates {
		snap.State = state.CloneStateMap(r.State)
	} else {
		snap.State = maps.Clone(r.State)
	}
	snap.Data = state.CloneData(r.Data)
	snap.keymap = maps.Clone(r.keymap)
	snap.effectiveKeymap = maps.Clone(r.effectiveKeymap)
	snap.keyBindings = r.keyBindings.Clone()
	snap.chord = r.chord.Clone()
	snap.Staged = slices.Clone(r.Staged)
	snap.Events = cloneEvents(r.Events)
	snap.focusStack = slices.Clone(r.focusStack)
	snap.stagedFocus = cloneFocusIntent(r.stagedFocus)
	snap.stagedScroll = slices.Clone(r.stagedScroll)
	snap.stagedClipboard = cloneStringPtr(r.stagedClipboard)
	snap.StateObservers = slices.Clone(r.StateObservers)
	snap.mouseOverride = cloneBoolPtr(r.mouseOverride)
	snap.GoActions = cloneGoActions(r.GoActions)
	snap.inlineActionKeys = maps.Clone(r.inlineActionKeys)
	snap.stagedEffects = slices.Clone(r.stagedEffects)
	return runtimeSnapshot{rt: snap, lua: luaSnap}, nil
}

func (r *Runtime) snapshotLua() (scriptlua.StateSnapshot, error) {
	if r.luaRender != nil {
		return scriptlua.Snapshot(r.L, r.actions, r.luaWatch.Functions, r.luaRender.SnapshotRoot())
	}
	return scriptlua.Snapshot(r.L, r.actions, r.luaWatch.Functions)
}

func (r *Runtime) restoreSnapshot(snap runtimeSnapshot) {
	liveL := r.L
	liveActions := r.actions
	liveClock := r.clock
	liveTasks := r.tasks
	liveChunkName := r.ChunkName
	liveClosed := r.closed
	liveInAction := r.inAction
	liveInRender := r.inRender
	liveFocusEventDepth := r.focusEventDepth
	liveObserverDepth := r.observerDepth
	liveNestedTxnErr := r.nestedTxnErr
	liveCloseLatch := r.closeLatch
	liveLastTxnHadEffects := r.lastTxnHadEffects
	liveDevDiagnostic := r.devDiagnostic
	liveAnchorDiagnostic := r.anchorDiagnostic
	liveLayoutSizeKnown := r.layoutSizeKnown
	liveAllowHostActions := r.AllowHostActions
	liveViewFunc := r.ViewFunc
	liveRequestPasteFn := r.RequestPasteFn
	liveRequestExecFn := r.RequestExecFn
	liveRequestSuspendFn := r.RequestSuspendFn
	liveCellBuf := r.cellBuf
	liveMeasureCache := r.measureCache
	liveLastLayoutW := r.lastLayoutW
	liveLastLayoutH := r.lastLayoutH
	liveLastLayoutRev := r.lastLayoutRev
	liveLastScrollDigest := r.lastScrollDigest
	liveGeneration := r.generation

	*r = snap.rt

	r.L = liveL
	r.actions = liveActions
	r.clock = liveClock
	r.tasks = liveTasks
	r.ChunkName = liveChunkName
	r.closed = liveClosed
	r.inAction = liveInAction
	r.inRender = liveInRender
	r.focusEventDepth = liveFocusEventDepth
	r.observerDepth = liveObserverDepth
	r.nestedTxnErr = liveNestedTxnErr
	r.closeLatch = liveCloseLatch
	r.lastTxnHadEffects = liveLastTxnHadEffects
	r.devDiagnostic = liveDevDiagnostic
	r.anchorDiagnostic = liveAnchorDiagnostic
	r.layoutSizeKnown = liveLayoutSizeKnown
	r.AllowHostActions = liveAllowHostActions
	r.ViewFunc = liveViewFunc
	r.RequestPasteFn = liveRequestPasteFn
	r.RequestExecFn = liveRequestExecFn
	r.RequestSuspendFn = liveRequestSuspendFn
	r.cellBuf = liveCellBuf
	r.measureCache = liveMeasureCache
	r.lastLayoutW = liveLastLayoutW
	r.lastLayoutH = liveLastLayoutH
	r.lastLayoutRev = liveLastLayoutRev
	r.lastScrollDigest = liveLastScrollDigest
	r.generation = liveGeneration

	r.chord.Clock = r.clock
	scriptlua.Restore(r.L, snap.lua)
}

type stateChange struct {
	key    string
	oldVal any
	newVal any
}

func (r *Runtime) notifyStateDiff(oldData map[string]any) {
	if len(r.StateObservers) == 0 {
		return
	}
	var changes []stateChange
	for k, v := range r.Data {
		if oldVal, exists := oldData[k]; !exists || !state.EqualValue(oldVal, v) {
			changes = append(changes, stateChange{key: k, oldVal: oldVal, newVal: v})
		}
	}
	for k, oldVal := range oldData {
		if _, exists := r.Data[k]; !exists {
			changes = append(changes, stateChange{key: k, oldVal: oldVal, newVal: nil})
		}
	}
	for _, ch := range changes {
		r.notifyState(ch.key, ch.oldVal, ch.newVal)
	}
}

func cloneEvents(events []HostEvent) []HostEvent {
	if len(events) == 0 {
		return nil
	}
	out := make([]HostEvent, len(events))
	for i, ev := range events {
		cloned, err := core.CloneValue(ev.Payload)
		if err != nil {
			cloned = ev.Payload
		}
		out[i] = HostEvent{Action: ev.Action, Payload: cloned}
	}
	return out
}

func (r *Runtime) Set(key string, value any) error {
	return r.focusEvent(func() error { return r.set(key, value) })
}

func (r *Runtime) set(key string, value any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if key == "" {
		return errors.New("empty model key")
	}
	cloned, err := core.CloneValue(value)
	if err != nil {
		return err
	}
	if r.inAction {
		r.setModelValue(key, cloned)
		return nil
	}
	if len(r.luaWatch.Keys) != 0 || r.luaRender != nil {
		return r.transactWithSnapshotOptions(func() error {
			r.setModelValue(key, cloned)
			return nil
		}, nil, r.luaRender != nil, r.dragID != "")
	}
	if r.observerDepth > maxObserverReentryDepth {
		return ErrObserverReentry
	}
	oldVal, existed := r.Data[key]
	if cloned == nil {
		delete(r.Data, key)
	} else {
		r.Data[key] = cloned
	}
	boundSnap := r.snapshotBoundStates()
	committed := false
	defer func() {
		if !committed {
			if existed {
				r.Data[key] = oldVal
			} else {
				delete(r.Data, key)
			}
			r.restoreBoundStates(boundSnap)
		}
	}()
	if err := core.ValidateModel(r.Data); err != nil {
		return err
	}
	r.syncBoundWidgets()
	if r.ViewFunc != nil {
		if err := r.commitView(r); err != nil {
			return err
		}
	} else {
		r.Revision++
		r.modelRev++
		r.layoutValid = false
	}
	committed = true
	if !existed || !state.EqualValue(oldVal, cloned) {
		r.notifyState(key, oldVal, cloned)
	}
	return nil
}

func (r *Runtime) setModelValue(key string, value any) {
	if value == nil {
		delete(r.Data, key)
	} else {
		r.Data[key] = value
	}
}

func (r *Runtime) Update(patch map[string]any) error {
	return r.focusEvent(func() error { return r.update(patch) })
}

func (r *Runtime) update(patch map[string]any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if len(patch) == 0 {
		return nil
	}
	if r.inAction {
		staged := make(map[string]any, len(patch))
		for k, v := range patch {
			if k == "" {
				return errors.New("empty model key")
			}
			cloned, err := core.CloneValue(v)
			if err != nil {
				return err
			}
			staged[k] = cloned
		}
		for k, cloned := range staged {
			if cloned == nil {
				delete(r.Data, k)
			} else {
				r.Data[k] = cloned
			}
		}
		return nil
	}
	if len(r.luaWatch.Keys) != 0 || r.luaRender != nil {
		return r.transactWithSnapshotOptions(func() error { return r.update(patch) }, nil, r.luaRender != nil, r.dragID != "")
	}
	if r.observerDepth > maxObserverReentryDepth {
		return ErrObserverReentry
	}
	oldData := state.CloneData(r.Data)
	boundSnap := r.snapshotBoundStates()
	committed := false
	defer func() {
		if !committed {
			r.Data = oldData
			r.restoreBoundStates(boundSnap)
		}
	}()
	for k, v := range patch {
		if k == "" {
			return errors.New("empty model key")
		}
		cloned, err := core.CloneValue(v)
		if err != nil {
			return err
		}
		if cloned == nil {
			delete(r.Data, k)
		} else {
			r.Data[k] = cloned
		}
	}
	if err := core.ValidateModel(r.Data); err != nil {
		return err
	}
	r.syncBoundWidgets()
	if r.ViewFunc != nil {
		if err := r.commitView(r); err != nil {
			return err
		}
	} else {
		r.Revision++
		r.modelRev++
		r.layoutValid = false
	}
	committed = true
	if len(r.StateObservers) > 0 {
		var changes []stateChange
		for k := range patch {
			oldVal := oldData[k]
			newVal := r.Data[k]
			if !state.EqualValue(oldVal, newVal) {
				changes = append(changes, stateChange{key: k, oldVal: oldVal, newVal: newVal})
			}
		}
		for _, ch := range changes {
			r.notifyState(ch.key, ch.oldVal, ch.newVal)
		}
	}
	return nil
}

func (r *Runtime) AddInt(key string, delta int) error {
	return r.Set(key, r.Int(key)+delta)
}

func (r *Runtime) ToggleBool(key string) error {
	return r.Set(key, !r.Bool(key))
}

func (r *Runtime) Toggle(key string) bool {
	current := r.Bool(key)
	next := !current
	if err := r.Set(key, next); err != nil {
		return current
	}
	return next
}

func (r *Runtime) Quit() error {
	return ErrQuit
}

func (r *Runtime) Patch(id string, props map[string]any) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if r.isReactive() {
		return errors.New("Patch is not supported in reactive ViewFunc mode")
	}
	op := widgets.Operation{ID: id, Props: props}
	if r.inAction {
		op.Props = make(map[string]any, len(props))
		for key, value := range props {
			owned, err := core.CloneValue(value)
			if err != nil {
				op.Err = fmt.Errorf("%s: %w", key, err)
				break
			}
			op.Props[key] = owned
		}
		r.Staged = append(r.Staged, op)
		return nil
	}
	r.Staged = append(r.Staged, op)
	return r.Commit()
}

func (r *Runtime) Replace(id string, subtree *widgets.Node) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if r.isReactive() {
		return errors.New("Replace is not supported in reactive ViewFunc mode")
	}
	op := widgets.Operation{ID: id, Tree: subtree, Replace: true}
	if r.inAction {
		op.Err = widgets.CheckTreeShape(subtree)
		if op.Err == nil {
			op.Tree = widgets.CloneNode(subtree)
			op.Err = sanitizeGoTreeProps(op.Tree)
		}
		if op.Err != nil {
			op.Tree = nil
		}
		r.Staged = append(r.Staged, op)
		return nil
	}
	r.Staged = append(r.Staged, op)
	return r.Commit()
}

func (r *Runtime) applyFocusIntent(intent *focusIntent) (postErr error, rollbackErr error) {
	if intent == nil {
		return nil, nil
	}
	id := intent.id
	if id == "" {
		r.Focus = ""
		return nil, nil
	}
	n := r.Nodes[id]
	if n == nil || !widgets.Focusable(n) {
		err := fmt.Errorf("invalid focus: %s (expected visible, enabled focusable node)", id)
		if intent.strict {
			return nil, fmt.Errorf("ui.focus: %w", err)
		}
		r.ReconcileFocus()
		return fmt.Errorf("action committed; focus: %w", err), nil
	}
	if !isNodeVisible(r.Root, n) {
		err := fmt.Errorf("invalid focus: %s (hidden ancestor)", id)
		if intent.strict {
			return nil, fmt.Errorf("ui.focus: %w", err)
		}
		r.ReconcileFocus()
		return fmt.Errorf("action committed; focus: %w", err), nil
	}
	if r.modalID != "" {
		insideModal := false
		if modal := r.Nodes[r.modalID]; modal != nil {
			insideModal = widgets.NodeInSubtree(modal, n)
		}
		if !insideModal {
			targetScopeID := ""
			for i := len(r.focusStack) - 2; i >= 1; i-- {
				if frameNode := r.Nodes[r.focusStack[i].ScopeID]; frameNode != nil && widgets.NodeInSubtree(frameNode, n) {
					targetScopeID = r.focusStack[i].ScopeID
					break
				}
			}
			r.syncFocusStackEntry(targetScopeID, id)
			if targetScopeID == "" {
				r.PreviousFocus = id
			}
			r.ReconcileFocus()
			return nil, nil
		}
	}
	r.Focus = id
	r.syncFocusStackEntry(r.modalID, id)
	return nil, nil
}

func (r *Runtime) commitStagedOps() error {
	if len(r.Staged) == 0 {
		return nil
	}
	staged := r.Staged
	r.Staged = nil
	if r.tryCommitCow(staged) {
		return nil
	}
	return r.commitFullClone(staged)
}

func describeOperationError(err error, index int, source core.SourceLocation) error {
	if source.Line > 0 {
		var detail *core.NodeError
		if !errors.As(err, &detail) {
			return fmt.Errorf("operations[%d] (%s): %w", index, source, err)
		}
		detail.Source = source
	}
	return fmt.Errorf("operations[%d]: %w", index, err)
}

func (r *Runtime) commitFullClone(staged []widgets.Operation) error {
	root := widgets.CloneNode(r.Root)
	origins := map[*widgets.Node]int{}
	properties := map[*widgets.Node]map[string]int{}
	operationError := func(err error) error {
		widgets.SetErrorNodePath(root, err)
		var detail *core.NodeError
		if errors.As(err, &detail) {
			nodeRef, _ := detail.NodeRef.(*widgets.Node)
			i := origins[nodeRef]
			if p := properties[nodeRef]; p != nil && p[detail.Property] != 0 {
				i = p[detail.Property]
			}
			if i == 0 && (nodeRef != nil || detail.NodeID != "") {
				targetID := detail.NodeID
				if nodeRef != nil {
					targetID = nodeRef.ID
				}
				for node, origin := range origins {
					if node.ID == targetID && origin > i {
						i = origin
					}
				}
			}
			if i != 0 {
				return describeOperationError(err, i, staged[i-1].Source)
			}
		}
		return err
	}
	hasReplacement := false
	for i, op := range staged {
		n := widgets.FindNode(root, op.ID)
		if n == nil {
			return describeOperationError(fmt.Errorf("unknown id %q", core.DiagnosticLabel(op.ID)), i+1, op.Source)
		}
		if widgets.IsSelectPopup(n) {
			return describeOperationError(fmt.Errorf("select popup %q is managed by its owner", core.DiagnosticLabel(op.ID)), i+1, op.Source)
		}
		if op.Err != nil {
			return describeOperationError(op.Err, i+1, op.Source)
		}
		if op.Replace {
			hasReplacement = true
			if err := widgets.CheckTreeShape(op.Tree); err != nil {
				return describeOperationError(err, i+1, op.Source)
			}
			var replace func(**widgets.Node)
			replace = func(p **widgets.Node) {
				if (*p).ID == op.ID {
					clonedSub := widgets.CloneNode(op.Tree)
					if clonedSub.ID == "" {
						clonedSub.ID = op.ID
					}
					for node := range widgets.Ordered(clonedSub) {
						origins[node] = i + 1
					}
					*p = clonedSub
					return
				}
				for idx := range (*p).Children {
					replace(&(*p).Children[idx])
				}
			}
			replace(&root)
		} else {
			if properties[n] == nil {
				properties[n] = map[string]int{}
			}
			for k, v := range op.Props {
				cloned, err := core.CloneValue(v)
				if err != nil {
					return describeOperationError(fmt.Errorf("property %q: %w", core.DiagnosticLabel(k), err), i+1, op.Source)
				}
				if cloned == nil {
					delete(n.Props, k)
				} else {
					n.Props[k] = cloned
				}
				properties[n][k] = i + 1
			}
		}
	}
	if hasReplacement {
		if r.L != nil {
			if err := r.resolveSlots(root, true); err != nil {
				return operationError(err)
			}
		}
		widgets.AutoAssignIDs(root)
	}
	candidate := *r
	candidate.GoActions = cloneGoActions(r.GoActions)
	candidate.focusStack = slices.Clone(r.focusStack)
	if e := candidate.bindInlineActions(root); e != nil {
		return operationError(e)
	}
	if e := sanitizeGoTreeProps(root); e != nil {
		return operationError(e)
	}
	ids, e := validateTree(root)
	if e != nil {
		return operationError(e)
	}
	candidate.Root = root
	candidate.treeIndex = nil
	if e := candidate.validateActions(); e != nil {
		return operationError(e)
	}
	candidate.Nodes = ids
	candidate.State = map[string]*state.WidgetState{}
	candidate.Data = state.CloneData(r.Data)
	if e := candidate.restore(r); e != nil {
		return operationError(e)
	}
	if e := core.ValidateModel(candidate.Data); e != nil {
		return e
	}
	candidate.reconcileTreeFocus(r)
	candidate.layoutValid = false
	candidate.structureRev++
	candidate.Revision++
	*r = candidate
	return nil
}

func (r *Runtime) Commit() error {
	return r.focusEvent(r.commit)
}

func (r *Runtime) commit() error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if len(r.Staged) == 0 && r.stagedFocus == nil {
		return nil
	}
	intent := r.stagedFocus
	defer func() { r.Staged = nil; r.stagedFocus = nil }()
	candidate := *r
	if len(candidate.Staged) > 0 {
		if err := candidate.commitStagedOps(); err != nil {
			return err
		}
	} else {
		candidate.ReconcileFocus()
		candidate.Revision++
	}
	postErr, rollbackErr := candidate.finalizeFocus(intent, nil)
	if rollbackErr != nil {
		return rollbackErr
	}
	candidate.Staged = nil
	candidate.stagedFocus = nil
	structureChanged := r.structureRev != candidate.structureRev
	*r = candidate
	if structureChanged {
		r.markDevBindings()
	}
	return postErr
}

func (r *Runtime) SetCommandGuard(guard core.CommandGuard) {
	if r != nil {
		r.CommandGuard = guard
	}
}

func (r *Runtime) copyEffect(eff Effect, depth int, remaining *int) (Effect, error) {
	if depth > 16 {
		return Effect{}, errors.New("effect nesting exceeds 16")
	}
	if eff.Action != "" && !r.hasAction(eff.Action) {
		return Effect{}, fmt.Errorf("unknown action %s", eff.Action)
	}
	if len(eff.Sequence) > *remaining {
		return Effect{}, errors.New("effect sequence exceeds limit")
	}
	*remaining -= len(eff.Sequence)
	if len(eff.Sequence) > 0 {
		steps := make([]Effect, len(eff.Sequence))
		for i, step := range eff.Sequence {
			owned, err := r.copyEffect(step, depth+1, remaining)
			if err != nil {
				return Effect{}, err
			}
			steps[i] = owned
		}
		eff.Sequence = steps
		if eff.Action == "" {
			eff.Action = steps[len(steps)-1].Action
		}
		return eff, nil
	}
	if eff.Work == nil {
		return Effect{}, errors.New("effect work is nil")
	}
	return eff, nil
}

func (r *Runtime) StageEffect(eff Effect) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	remaining := MaxStagedEffects
	owned, err := r.copyEffect(eff, 0, &remaining)
	if err != nil {
		return err
	}
	if owned.Action == "" {
		return errors.New("effect requires a result action")
	}
	if r.inAction {
		if len(r.stagedEffects) >= MaxStagedEffects {
			return errors.New("too many staged effects")
		}
		r.stagedEffects = append(r.stagedEffects, owned)
		return nil
	}
	return r.runEffects([]Effect{owned})
}

func runEffectSequence(ctx context.Context, tc core.TimerClock, steps []Effect) (map[string]any, error) {
	var out map[string]any
	for _, step := range steps {
		if step.Delay > 0 {
			timer := tc.NewTimer(step.Delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C():
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var err error
		if len(step.Sequence) > 0 {
			out, err = runEffectSequence(ctx, tc, step.Sequence)
		} else {
			out, err = step.Work(ctx)
		}
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *Runtime) runEffects(effects []Effect) error {
	tc := core.ResolveTimerClock(r.clock)
	for _, eff := range effects {
		if r.isClosed() {
			return errors.New("runtime closed")
		}
		work := eff.Work
		if len(eff.Sequence) > 0 {
			steps := eff.Sequence
			work = func(ctx context.Context) (map[string]any, error) {
				return runEffectSequence(ctx, tc, steps)
			}
		}
		var err error
		switch {
		case eff.Delay > 0:
			_, err = r.StartTaskDebounced(eff.Name, eff.Delay, eff.Action, work)
		case eff.Name != "":
			_, err = r.StartTaskNamed(eff.Name, eff.Action, work)
		default:
			_, err = r.StartTask(eff.Action, work)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Runtime) DispatchCommand(cmd core.Command) error {
	return r.focusEvent(func() error { return r.dispatchCommand(cmd) })
}

func (r *Runtime) dispatchCommand(cmd core.Command) error {
	return r.dispatchPreparedCommand(cmd, nil)
}

func (r *Runtime) dispatchPreparedCommand(cmd core.Command, prepare func() error) (result error) {
	if telemetry := r.devCapture(); telemetry != nil && !r.inAction && !r.inRender && cmd.ID != "" {
		defer func() { telemetry.recordCommand(cmd.Origin, result) }()
	}
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if r.inAction {
		return errors.New("nested action is not allowed")
	}
	if cmd.ID == "" && prepare == nil {
		return nil
	}
	var privateEditor *widgets.Node
	if cmd.Origin == core.OriginWidget {
		if _, ok := cmd.Payload["value"].(string); ok {
			privateEditor = r.Nodes[cmd.NodeID]
		}
	}
	if cmd.ID != "" {
		if err := r.authorizeCommand(cmd); err != nil {
			return maskEditorError(privateEditor, err)
		}
	}
	snapshotLua := r.luaRender != nil || (!r.privateSlotAction(cmd.ID) && cmd.ID != "")
	return maskEditorError(privateEditor, r.transactWithSnapshot(func() error {
		if prepare != nil {
			if err := prepare(); err != nil {
				return err
			}
		}
		if cmd.ID == "" {
			return nil
		}
		return r.runAction(cmd.ID, cmd.Payload)
	}, nil, snapshotLua))
}

func (r *Runtime) authorizeCommand(cmd core.Command) error {
	if cmd.Origin == "" {
		cmd.Origin = core.OriginProgram
	}
	if !r.hasAction(cmd.ID) {
		return fmt.Errorf("unknown action %s", cmd.ID)
	}
	if r.CommandGuard != nil {
		return r.CommandGuard(cmd)
	}
	return nil
}

func (r *Runtime) Action(name string, event map[string]any) error {
	return r.DispatchCommand(core.Command{
		ID:      name,
		Origin:  core.OriginProgram,
		Focus:   r.Focus,
		Payload: event,
	})
}

func (r *Runtime) Batch(fn func() error) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if fn == nil {
		return nil
	}
	if r.inAction {
		returned := false
		defer func() {
			if !returned && r.nestedTxnErr == nil {
				r.nestedTxnErr = errors.New("nested batch panicked")
			}
		}()
		err := fn()
		returned = true
		if err != nil && !errors.Is(err, ErrQuit) && r.nestedTxnErr == nil {
			r.nestedTxnErr = err
		}
		return err
	}
	return r.focusEvent(func() error { return r.transact(fn, nil) })
}

func (r *Runtime) transact(body, finalizeTree func() error) error {
	return r.transactWithSnapshot(body, finalizeTree, true)
}

func (r *Runtime) transactWithSnapshot(body, finalizeTree func() error, snapshotLua bool) error {
	return r.transactWithSnapshotOptions(body, finalizeTree, snapshotLua, true)
}

func (r *Runtime) transactWithSnapshotOptions(body, finalizeTree func() error, snapshotLua, cloneWidgetStates bool) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender {
		return ErrMutationDuringRender
	}
	if r.inAction {
		return errors.New("nested action is not allowed")
	}
	if r.observerDepth > maxObserverReentryDepth {
		return ErrObserverReentry
	}
	snap, err := r.takeSnapshot(snapshotLua, cloneWidgetStates)
	if err != nil {
		return err
	}
	r.Staged = nil
	r.stagedFocus = nil
	r.stagedScroll = nil
	r.stagedEffects = nil
	r.stagedClipboard = nil
	r.nestedTxnErr = nil
	r.inAction = true
	committed := false
	defer func() {
		r.inAction = false
		r.nestedTxnErr = nil
		if !committed {
			r.restoreSnapshot(snap)
		}
	}()
	quitRequested := false
	if err := body(); err != nil {
		if errors.Is(err, ErrQuit) {
			quitRequested = true
		} else {
			return err
		}
	}
	if r.nestedTxnErr != nil {
		return r.nestedTxnErr
	}
	if e := core.ValidateModel(r.Data); e != nil {
		return e
	}
	intent := r.stagedFocus
	r.stagedFocus = nil
	hadTreeUpdate := len(r.Staged) > 0 || r.isReactive()
	if len(r.Staged) > 0 {
		if e := r.commitStagedOps(); e != nil {
			return e
		}
	}
	var memo memoCache
	if r.isReactive() {
		r.syncBoundWidgets()
		memo, err = r.reconcileView(r)
		if err != nil {
			return err
		}
	}
	r.syncBoundWidgets()
	if !hadTreeUpdate {
		r.ReconcileFocus()
	}
	if finalizeTree != nil {
		if err := finalizeTree(); err != nil {
			return err
		}
	}
	for _, request := range r.stagedScroll {
		if err := r.applyScrollRequest(request); err != nil {
			return err
		}
	}
	r.stagedScroll = nil
	var previousTree *Runtime
	previewMemo := len(memo.entries) != 0 && r.needsFocusLayout() && r.layoutSizeKnown
	if r.Root != snap.rt.Root || previewMemo {
		previousTree = &snap.rt
	}
	var focusErr, focusRollbackErr error
	if previewMemo {
		focusErr, focusRollbackErr = r.reconcilePreviewFocus(previousTree, intent)
	} else {
		focusErr, focusRollbackErr = r.finalizeFocus(intent, previousTree)
	}
	if focusRollbackErr != nil {
		return focusRollbackErr
	}
	watchChanges := r.luaWatchChanges(snap.rt.Data)
	if r.inWatch && len(watchChanges) != 0 {
		return fmt.Errorf("watch cannot change watched key %q", watchChanges[0].key)
	}
	r.Revision = snap.rt.Revision + 1
	r.modelRev = snap.rt.modelRev + 1
	r.layoutValid = false
	pendingEffects := r.stagedEffects
	r.stagedEffects = nil
	clipboardText := r.stagedClipboard
	r.stagedClipboard = nil
	r.lastTxnHadEffects = !quitRequested && len(pendingEffects) > 0
	if r.isReactive() {
		r.memo = memo
	}
	committed = true
	r.inAction = false
	r.nestedTxnErr = nil
	if r.structureRev != snap.rt.structureRev {
		r.markDevBindings()
	}
	if telemetry := r.devCapture(); telemetry != nil && len(r.Events) > len(snap.rt.Events) {
		for _, e := range r.Events[len(snap.rt.Events):] {
			telemetry.recordHost(e.Action)
		}
	}
	if r.needsFocusLayout() && r.layoutSizeKnown {
		r.refreshAnchors()
		if !previewMemo && previousTree != nil && intent == nil {
			r.reconcileFocusMounts(previousTree)
		}
	}
	r.syncCloseLatch()
	effectErr := focusErr
	if clipboardText != nil {
		if err := r.ClipboardAdapter().Write(*clipboardText); err != nil {
			effectErr = errors.Join(effectErr, fmt.Errorf("action committed; clipboard write: %w", err))
		}
	}
	r.notifyStateDiff(snap.rt.Data)
	if !quitRequested && len(pendingEffects) > 0 {
		if err := r.runEffects(pendingEffects); err != nil {
			effectErr = errors.Join(effectErr, fmt.Errorf("action committed; starting effects: %w", err))
		}
	}
	if quitRequested {
		return ErrQuit
	}
	return errors.Join(effectErr, r.runLuaWatch(watchChanges))
}

func (r *Runtime) runAction(name string, event map[string]any) error {
	if r.hasLuaAction(name) {
		return scriptlua.CallAction(r.L, r.actions, name, event)
	}
	if r.hasGoAction(name) {
		return r.GoActions[name](r, event)
	}
	if r.AllowHostActions && !r.privateSlotAction(name) {
		return r.EnqueueEvent(name, event)
	}
	return nil
}

func (r *Runtime) changed(n *widgets.Node, s *state.WidgetState) error {
	boundKey := widgets.Str(n, "bind", "")
	action := widgets.Str(n, "on_change", "")
	if r.privateSlotAction(action) || ((len(r.luaWatch.Keys) != 0 || r.luaRender != nil) && !r.inAction) {
		cmd := r.editorChangeCommand(n, s, action)
		return r.focusEvent(func() error {
			return r.dispatchPreparedCommand(cmd, func() error {
				r.State[n.ID] = s
				if boundKey != "" {
					r.Data[boundKey] = s.Value
					return core.ValidateModel(r.Data)
				}
				return nil
			})
		})
	}
	current := r.State[n.ID]
	before := *current
	*current = *s
	var oldBound any
	var hadBound bool
	if boundKey != "" {
		oldBound, hadBound = r.Data[boundKey]
		r.Data[boundKey] = s.Value
	}
	restoreEdit := func() {
		*current = before
		if boundKey != "" {
			if hadBound {
				r.Data[boundKey] = oldBound
			} else {
				delete(r.Data, boundKey)
			}
		}
	}
	if boundKey != "" {
		if err := core.ValidateModel(r.Data); err != nil {
			restoreEdit()
			return err
		}
	}
	if action == "" {
		if r.inAction {
			r.syncBoundWidgets()
			return nil
		}
		if r.ViewFunc != nil {
			committed := false
			defer func() {
				if !committed {
					restoreEdit()
				}
			}()
			if err := r.commitView(r); err != nil {
				return maskEditorError(n, err)
			}
			committed = true
		} else {
			r.syncBoundWidgets()
			r.Revision++
			r.layoutValid = false
		}
		if boundKey != "" && (!hadBound || !state.EqualValue(oldBound, s.Value)) {
			r.notifyState(boundKey, oldBound, s.Value)
		}
		return nil
	}
	err := r.DispatchCommand(r.editorChangeCommand(n, s, action))
	if err != nil {
		r.Revision++
		return err
	}
	if boundKey != "" && state.EqualValue(s.Value, r.Data[boundKey]) && (!hadBound || !state.EqualValue(oldBound, s.Value)) {
		r.notifyState(boundKey, oldBound, s.Value)
	}
	return nil
}

func (r *Runtime) editorChangeCommand(n *widgets.Node, s *state.WidgetState, action string) core.Command {
	return core.Command{
		ID:      action,
		Origin:  core.OriginWidget,
		NodeID:  n.ID,
		Focus:   r.Focus,
		Payload: map[string]any{"id": n.ID, "value": s.Value, "error": editors.Validation(n, s.Value)},
	}
}
