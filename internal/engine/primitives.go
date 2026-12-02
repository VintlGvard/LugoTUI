package engine

import (
	"time"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
)

type primitiveState = state.PrimitiveState

func clonePrimitiveState(s *primitiveState) *primitiveState { return state.ClonePrimitiveState(s) }

func primitiveInterval(n *Node) time.Duration { return primitives.Interval(n) }

func primitiveBool(n *Node, key string, fallback bool) bool {
	return primitives.Bool(n, key, fallback)
}

func primitiveStrings(v any) ([]string, bool) { return primitives.Strings(v) }

func validatePercentFormat(s string) error { return primitives.ValidatePercentFormat(s) }

func validatePrimitive(n *Node) error { return primitives.Validate(n) }

func (r *Runtime) primitive(n *Node) *primitiveState {
	return primitives.EnsureState(r.widgetContext(), n)
}

func primitivePages(n *Node) int { return primitives.Pages(n) }

func primitiveFrames(n *Node) []string { return primitives.Frames(n) }

func primitiveText(n *Node) string { return primitives.Text(n) }
