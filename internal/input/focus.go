package input

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type FocusFrame struct {
	ScopeID      string
	ScopeType    string
	Layer        int
	ZIndex       float64
	Preorder     int
	Epoch        uint64
	LastFocus    string
	LastIndex    int
	ArmAt        time.Time
	GuardPainted bool
	GuardDelay   time.Duration
}

type BackdropPress struct {
	Captured bool
	Epoch    uint64
}

type State struct {
	ModalID         string
	PreviousFocus   string
	FocusStack      []FocusFrame
	FocusEpoch      uint64
	StagedFocus     *string
	DragID          string
	Selecting       bool
	HoveredID       string
	MouseDown       bool
	DownButton      core.MouseButton
	LastClickX      int
	LastClickY      int
	LastClickButton core.MouseButton
	LastClickTime   time.Time
	ClickCount      int
	BackdropPress   BackdropPress
	Chord           *ChordState
}

func (st *State) ActiveModalEpoch() uint64 {
	if st == nil || len(st.FocusStack) < 2 {
		return 0
	}
	return st.FocusStack[len(st.FocusStack)-1].Epoch
}

func ActivationBlocked(ctx *widgets.Context, st *State) bool {
	if st == nil || len(st.FocusStack) < 2 {
		return false
	}
	top := st.FocusStack[len(st.FocusStack)-1]
	return top.GuardDelay > 0 && (!top.GuardPainted || clockNow(ctx).Before(top.ArmAt))
}

func clockNow(ctx *widgets.Context) time.Time {
	if ctx != nil && ctx.Clock != nil {
		return ctx.Clock.Now()
	}
	return time.Now()
}

func updateActivationGuard(ctx *widgets.Context, frame *FocusFrame, modal *widgets.Node) {
	delay := time.Duration(widgets.Num(modal, "arm_delay", 0)) * time.Millisecond
	if delay == 0 && widgets.Flag(modal, "guard_activation") {
		delay = 150 * time.Millisecond
	}
	if delay != frame.GuardDelay {
		frame.GuardPainted = false
		frame.GuardDelay = delay
		if delay > 0 {
			frame.ArmAt = clockNow(ctx).Add(delay)
		}
	}
}

func Scope(root *widgets.Node) *widgets.Node {
	if root == nil {
		return nil
	}
	if s := widgets.BuildOverlayIndex(root, 0, 0).ActiveScope(); s != nil {
		return s
	}
	return root
}

func ScopeFromContext(ctx *widgets.Context) *widgets.Node {
	if ctx == nil || ctx.Root == nil {
		return nil
	}
	if s := widgets.ResolveOverlayIndex(ctx).ActiveScope(); s != nil {
		return s
	}
	return ctx.Root
}

func InScope(root, target *widgets.Node) bool {
	if root == nil || target == nil {
		return false
	}
	return widgets.BuildOverlayIndex(root, 0, 0).InScope(target)
}

func InScopeFromContext(ctx *widgets.Context, target *widgets.Node) bool {
	if ctx == nil || ctx.Root == nil || target == nil {
		return false
	}
	return widgets.ResolveOverlayIndex(ctx).InScope(target)
}

func NodeVisibleForFocus(root, n *widgets.Node) bool {
	if !widgets.Focusable(n) {
		return false
	}
	if root != nil && (root.Clip.W > 0 || root.Clip.H > 0) {
		return n.Clip.W > 0 && n.Clip.H > 0
	}
	return true
}

func ExplicitNavTarget(n *widgets.Node, dir string) (string, bool) {
	if s := widgets.Str(n, "nav_"+dir, ""); s != "" {
		if s == "none" || s == "false" {
			return "", true
		}
		return s, false
	}
	if navMap, ok := n.Props["nav"].(map[string]any); ok {
		if s, ok := navMap[dir].(string); ok && s != "" {
			if s == "none" || s == "false" {
				return "", true
			}
			return s, false
		}
	}
	return "", false
}

func FindDirectionNode(root, curr *widgets.Node, dir string) *widgets.Node {
	if curr == nil {
		return nil
	}
	targetID, disabled := ExplicitNavTarget(curr, dir)
	if disabled {
		return nil
	}
	scope := Scope(root)
	if targetID != "" {
		for n := range widgets.VisibleNodes(scope) {
			if n.ID == targetID && NodeVisibleForFocus(root, n) {
				return n
			}
		}
		return nil
	}
	c := curr.Clip
	cx1, cy1, cx2, cy2 := float64(c.X), float64(c.Y), float64(c.X+c.W), float64(c.Y+c.H)
	cxMid, cyMid := (cx1+cx2)*0.5, (cy1+cy2)*0.5
	var best *widgets.Node
	bestScore := math.MaxFloat64
	for n := range widgets.VisibleNodes(scope) {
		if n.ID == curr.ID || !widgets.Focusable(n) || n.Clip.W <= 0 || n.Clip.H <= 0 {
			continue
		}
		nc := n.Clip
		nx1, ny1, nx2, ny2 := float64(nc.X), float64(nc.Y), float64(nc.X+nc.W), float64(nc.Y+nc.H)
		nxMid, nyMid := (nx1+nx2)*0.5, (ny1+ny2)*0.5
		var primary, secondary, overlap float64
		valid := false
		switch dir {
		case "up":
			if ny2 <= cy1 || (nyMid < cyMid && ny1 < cy1) {
				valid, primary = true, cy1-ny2
				if primary < 0 {
					primary = cyMid - nyMid
				}
				overlap = min(cx2, nx2) - max(cx1, nx1)
				if overlap <= 0 {
					secondary = max(0, max(cx1-nx2, nx1-cx2))
				}
				secondary += math.Abs(cxMid-nxMid) * 0.2
			}
		case "down":
			if ny1 >= cy2 || (nyMid > cyMid && ny2 > cy2) {
				valid, primary = true, ny1-cy2
				if primary < 0 {
					primary = nyMid - cyMid
				}
				overlap = min(cx2, nx2) - max(cx1, nx1)
				if overlap <= 0 {
					secondary = max(0, max(cx1-nx2, nx1-cx2))
				}
				secondary += math.Abs(cxMid-nxMid) * 0.2
			}
		case "left":
			if nx2 <= cx1 || (nxMid < cxMid && nx1 < cx1) {
				valid, primary = true, cx1-nx2
				if primary < 0 {
					primary = cxMid - nxMid
				}
				overlap = min(cy2, ny2) - max(cy1, ny1)
				if overlap <= 0 {
					secondary = max(0, max(cy1-ny2, ny1-cy2))
				}
				secondary += math.Abs(cyMid-nyMid) * 0.2
			}
		case "right":
			if nx1 >= cx2 || (nxMid > cxMid && nx2 > cx2) {
				valid, primary = true, nx1-cx2
				if primary < 0 {
					primary = nxMid - cxMid
				}
				overlap = min(cy2, ny2) - max(cy1, ny1)
				if overlap <= 0 {
					secondary = max(0, max(cy1-ny2, ny1-cy2))
				}
				secondary += math.Abs(cyMid-nyMid) * 0.2
			}
		}
		if valid && primary >= 0 {
			score := primary + secondary*2.5
			if overlap > 0 {
				score *= 0.6
			}
			if score < bestScore {
				bestScore, best = score, n
			}
		}
	}
	return best
}

func NextFocusable(ctx *widgets.Context, st *State, back bool) string {
	ReconcileFocus(ctx, st)
	var nodes []*widgets.Node
	for n := range widgets.VisibleNodes(ScopeFromContext(ctx)) {
		if NodeVisibleForFocus(ctx.Root, n) {
			nodes = append(nodes, n)
		}
	}
	if len(nodes) == 0 {
		return ""
	}
	current := ctx.Focus
	if st != nil && st.StagedFocus != nil {
		current = *st.StagedFocus
	}
	index := -1
	for i, n := range nodes {
		if n.ID == current {
			index = i
			break
		}
	}
	if index < 0 {
		if back {
			return nodes[len(nodes)-1].ID
		}
		return nodes[0].ID
	}
	delta := 1
	if back {
		delta = -1
	}
	return nodes[(index+delta+len(nodes))%len(nodes)].ID
}

func FocusStep(ctx *widgets.Context, st *State, back bool) {
	if next := NextFocusable(ctx, st, back); next != "" {
		ctx.Focus = next
		RecordTopFocus(ctx, st, next)
	}
}

func RecordTopFocus(ctx *widgets.Context, st *State, focusID string) {
	if ctx == nil || st == nil || len(st.FocusStack) == 0 {
		return
	}
	top := &st.FocusStack[len(st.FocusStack)-1]
	scope := ctx.Root
	if top.ScopeID != "" && ctx.Nodes != nil {
		scope = ctx.Nodes[top.ScopeID]
	}
	if idx := indexOfNodeID(ScopeFocusables(ctx.Root, scope), focusID); idx >= 0 {
		top.LastFocus = focusID
		top.LastIndex = idx
	}
}

func FocusDirection(ctx *widgets.Context, st *State, dir string) bool {
	ReconcileFocus(ctx, st)
	curr := ctx.Nodes[ctx.Focus]
	if curr == nil {
		return false
	}
	target := FindDirectionNode(ctx.Root, curr, dir)
	if target != nil && target.ID != curr.ID {
		ctx.Focus = target.ID
		return true
	}
	return false
}

func (st *State) cancelTextDrag() {
	if st != nil && st.Selecting {
		st.Selecting = false
		st.DragID = ""
	}
}

func ReconcileTextSelection(ctx *widgets.Context, st *State) {
	if !ctx.Selection.Active {
		st.cancelTextDrag()
		return
	}
	n := ctx.Nodes[ctx.Selection.NodeID]
	if ctx.ValidTextSelection(n) {
		overlays := widgets.ResolveOverlayIndex(ctx)
		if overlays.InScope(n) && overlays.IsMouseReachable(n) {
			ctx.AdvanceTextSelectionSource(n)
			return
		}
	}
	ctx.ClearTextSelection()
	st.cancelTextDrag()
}

func ScopeFocusables(root, scope *widgets.Node) []*widgets.Node {
	return appendScopeFocusables(nil, root, scope)
}

func appendScopeFocusables(out []*widgets.Node, root, scope *widgets.Node) []*widgets.Node {
	if root == nil || scope == nil {
		return nil
	}
	for n := range widgets.VisibleNodes(scope) {
		if widgets.Focusable(n) {
			out = append(out, n)
		}
	}
	return out
}

func indexOfNodeID(nodes []*widgets.Node, id string) int {
	if id == "" {
		return -1
	}
	for i, n := range nodes {
		if n.ID == id {
			return i
		}
	}
	return -1
}

func ReconcileFocus(ctx *widgets.Context, st *State) {
	overlays := widgets.ResolveOverlayIndex(ctx)
	scope := ScopeFromContext(ctx)
	activeModalID := ""
	if overlays != nil {
		activeModalID = overlays.ActiveModalID()
	} else if scope != nil && scope != ctx.Root {
		activeModalID = scope.ID
	}

	var local [16]*widgets.Node
	focusables := appendScopeFocusables(local[:0], ctx.Root, scope)

	if st != nil {
		prevModalEpoch := st.ActiveModalEpoch()
		oldByScope := make(map[string]FocusFrame, len(st.FocusStack)+1)
		for _, f := range st.FocusStack {
			oldByScope[f.ScopeID] = f
		}
		prevTopScopeID := st.ModalID
		if len(st.FocusStack) > 0 {
			prevTopScopeID = st.FocusStack[len(st.FocusStack)-1].ScopeID
		}
		if prevTopFrame, ok := oldByScope[prevTopScopeID]; ok {
			if ctx.Focus != "" {
				var prevScopeNode *widgets.Node
				if prevTopScopeID == "" {
					prevScopeNode = ctx.Root
				} else if ctx.Nodes != nil {
					prevScopeNode = ctx.Nodes[prevTopScopeID]
				}
				if prevScopeNode != nil && !widgets.Flag(prevScopeNode, "hidden") {
					previous := focusables
					if prevScopeNode != scope {
						previous = ScopeFocusables(ctx.Root, prevScopeNode)
					}
					if idx := indexOfNodeID(previous, ctx.Focus); idx >= 0 {
						prevTopFrame.LastFocus = ctx.Focus
						prevTopFrame.LastIndex = idx
						oldByScope[prevTopScopeID] = prevTopFrame
					}
				}
			}
		} else if prevTopScopeID == "" && ctx.Focus != "" {
			idx := indexOfNodeID(ScopeFocusables(ctx.Root, ctx.Root), ctx.Focus)
			if idx < 0 {
				idx = 0
			}
			oldByScope[""] = FocusFrame{
				ScopeID:   "",
				LastFocus: ctx.Focus,
				LastIndex: idx,
			}
		}
		if len(st.FocusStack) == 0 && prevTopScopeID != "" && st.PreviousFocus != "" {
			base := oldByScope[""]
			if base.LastFocus == "" {
				base.ScopeID = ""
				base.LastFocus = st.PreviousFocus
				if idx := indexOfNodeID(ScopeFocusables(ctx.Root, ctx.Root), st.PreviousFocus); idx >= 0 {
					base.LastIndex = idx
				}
				oldByScope[""] = base
			}
		}

		var modals []widgets.OverlayEntry
		if overlays != nil {
			modals = overlays.Modals
		}
		nextStack := make([]FocusFrame, 0, 1+len(modals))
		baseFrame := oldByScope[""]
		baseFrame.ScopeID = ""
		nextStack = append(nextStack, baseFrame)
		for _, m := range modals {
			var frame FocusFrame
			if prev, ok := oldByScope[m.Node.ID]; ok && prev.ScopeType == m.Node.Type {
				frame = prev
			} else {
				st.FocusEpoch++
				frame = FocusFrame{ScopeID: m.Node.ID, ScopeType: m.Node.Type, Epoch: st.FocusEpoch}
			}
			frame.Layer, frame.ZIndex, frame.Preorder = m.Layer, m.ZIndex, m.Preorder
			updateActivationGuard(ctx, &frame, m.Node)
			nextStack = append(nextStack, frame)
		}

		top := &nextStack[len(nextStack)-1]
		topChanged := activeModalID != prevTopScopeID || top.Epoch != prevModalEpoch
		if topChanged {
			st.BackdropPress.Epoch = 0
			if st.Chord != nil {
				st.Chord.Reset()
			}
			ctx.ClearTextSelection()
			st.cancelTextDrag()
			CancelSplitCapture(ctx, st)
			if n := ctx.Nodes[st.DragID]; editorNode(n) {
				st.DragID = ""
			}
			if top.LastFocus != "" {
				if idx := indexOfNodeID(focusables, top.LastFocus); idx >= 0 {
					ctx.Focus = top.LastFocus
				} else if len(focusables) > 0 {
					fallbackIdx := min(max(0, top.LastIndex), len(focusables)-1)
					ctx.Focus = focusables[fallbackIdx].ID
				} else {
					ctx.Focus = ""
				}
			} else if len(focusables) > 0 {
				ctx.Focus = focusables[0].ID
			} else {
				ctx.Focus = ""
			}
		} else {
			if indexOfNodeID(focusables, ctx.Focus) < 0 {
				if top.LastFocus != "" && len(focusables) > 0 {
					fallbackIdx := min(max(0, top.LastIndex), len(focusables)-1)
					ctx.Focus = focusables[fallbackIdx].ID
				} else if len(focusables) > 0 {
					ctx.Focus = focusables[0].ID
				} else {
					ctx.Focus = ""
				}
			}
		}

		if idx := indexOfNodeID(focusables, ctx.Focus); idx >= 0 {
			top.LastFocus = ctx.Focus
			top.LastIndex = idx
		} else {
			top.LastFocus = ""
			top.LastIndex = 0
		}

		st.FocusStack = nextStack
		st.ModalID = activeModalID
		if len(nextStack) > 1 {
			st.PreviousFocus = nextStack[len(nextStack)-2].LastFocus
		} else {
			st.PreviousFocus = ""
		}
	} else {
		if indexOfNodeID(focusables, ctx.Focus) < 0 {
			if len(focusables) > 0 {
				ctx.Focus = focusables[0].ID
			} else {
				ctx.Focus = ""
			}
		}
	}

	ReconcileTextSelection(ctx, st)
	if st != nil && st.HoveredID != "" {
		hoverOK := false
		if hn := ctx.Nodes[st.HoveredID]; hn != nil && !widgets.Flag(hn, "disabled") && !widgets.Flag(hn, "hidden") && overlays.IsMouseReachable(hn) {
			hoverOK = true
		}
		if !hoverOK {
			st.HoveredID = ""
			ctx.Hovered = ""
		} else {
			ctx.Hovered = st.HoveredID
		}
	} else if st != nil {
		ctx.Hovered = ""
	}
}

func SetFocus(ctx *widgets.Context, id string) error {
	if ctx == nil {
		return errors.New("runtime closed")
	}
	if id == "" {
		ctx.Focus = ""
		return nil
	}
	n := ctx.Nodes[id]
	if n == nil || !widgets.Focusable(n) {
		return fmt.Errorf("invalid focus: %s (expected visible, enabled focusable node)", id)
	}
	visible := false
	for node := range widgets.VisibleNodes(ctx.Root) {
		if node == n {
			visible = true
			break
		}
	}
	if !visible {
		return fmt.Errorf("invalid focus: %s (hidden ancestor)", id)
	}
	if !InScopeFromContext(ctx, n) {
		return fmt.Errorf("invalid focus: %s (outside active modal)", id)
	}
	ctx.Focus = id
	return nil
}
