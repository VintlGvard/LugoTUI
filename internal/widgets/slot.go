package widgets

import (
	"errors"
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func ValidateSlotNode(n *Node) error {
	if _, ok := core.SlotName(n.ID); !ok || len(n.Children) != 1 {
		return errors.New("slot requires its derived ID and one mounted Go subtree")
	}
	for key := range n.Props {
		if !core.IsSlotLayoutProp(key) {
			return fmt.Errorf("slot does not accept property %q", key)
		}
	}
	return nil
}
