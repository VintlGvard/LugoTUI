package widgets

import (
	"errors"
	"maps"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func HasAnchor(n *Node) bool {
	return n != nil && (n.Props["anchor"] != nil || IsSelectPopup(n))
}

func Hidden(n *Node) bool {
	return n != nil && (n.Cache.AnchorUnresolved || n.Cache.LayoutInactive || Flag(n, "hidden"))
}

func (n *Node) Anchor(spec core.AnchorSpec) *Node {
	props := map[string]any{
		"target": spec.TargetID, "offset_x": spec.OffsetX, "offset_y": spec.OffsetY,
		"flip": spec.Flip, "clamp": spec.Clamp,
	}
	if spec.Placement != "" {
		props["placement"] = spec.Placement
	}
	return n.Prop("anchor", props)
}

func (n *Node) AnchorTo(target, placement string) *Node {
	return n.setAnchorFields(map[string]any{"target": target, "placement": placement})
}

func (n *Node) AnchorOffset(x, y int) *Node {
	return n.setAnchorFields(map[string]any{"offset_x": x, "offset_y": y})
}

func (n *Node) AnchorFlip(v bool) *Node  { return n.setAnchorFields(map[string]any{"flip": v}) }
func (n *Node) AnchorClamp(v bool) *Node { return n.setAnchorFields(map[string]any{"clamp": v}) }

func (n *Node) setAnchorFields(fields map[string]any) *Node {
	if old, ok := n.Props["anchor"].(map[string]any); ok {
		props := maps.Clone(old)
		if _, replacesTarget := fields["target"]; replacesTarget {
			delete(props, "target_id")
		}
		maps.Copy(props, fields)
		fields = props
	}
	return n.Prop("anchor", fields)
}

type AnchorLink struct {
	Node, Target *Node
	Spec         core.AnchorSpec
	Visible      bool
}

func AnchorLinks(root *Node) ([]AnchorLink, error) {
	var anchors []*Node
	for node := range Ordered(root) {
		if HasAnchor(node) {
			anchors = append(anchors, node)
		}
	}
	if len(anchors) == 0 {
		return nil, nil
	}
	type location struct {
		node, parent, anchoredParent *Node
		visible                      bool
	}
	locations := make(map[string]location)
	sources := make(map[*Node]location, len(anchors))
	var index func(*Node, *Node, *Node, bool)
	index = func(node, parent, anchor *Node, visible bool) {
		if node == nil {
			return
		}
		visible = visible && !node.Cache.LayoutInactive && !Flag(node, "hidden")
		loc := location{node, parent, anchor, visible}
		if node.ID != "" {
			locations[node.ID] = loc
		}
		if HasAnchor(node) {
			sources[node] = loc
			anchor = node
		}
		for _, child := range node.Children {
			index(child, node, anchor, visible)
		}
	}
	index(root, nil, nil, true)
	links := make([]AnchorLink, 0, len(anchors))
	for _, node := range anchors {
		source := sources[node]
		if IsSelectPopup(node) {
			owner := source.parent
			if owner == nil || owner.Type != "select" {
				return nil, &core.NodeError{NodeID: node.ID, NodeType: node.Type, Property: "anchor", NodeRef: node, Err: errors.New("select popup requires a select parent")}
			}
			spec := core.AnchorSpec{TargetID: owner.ID, Placement: core.AnchorBelow, Flip: true, Clamp: true}
			links = append(links, AnchorLink{node, owner, spec, source.visible})
			continue
		}
		spec, err := core.ParseAnchor(node.Props["anchor"])
		target := locations[spec.TargetID]
		switch {
		case err != nil:
		case node == root:
			err = errors.New("root cannot be anchored")
		case target.node == node:
			err = errors.New("anchor cycle: target is the anchored node")
		case source.anchoredParent != nil || target.anchoredParent != nil || HasAnchor(target.node):
			err = errors.New("anchor chains and cycles are not supported")
		}
		if err != nil {
			return nil, &core.NodeError{NodeID: node.ID, NodeType: node.Type, Property: "anchor", NodeRef: node, Err: err}
		}
		links = append(links, AnchorLink{node, target.node, spec, source.visible && target.visible})
	}
	return links, nil
}
