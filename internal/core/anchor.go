package core

import (
	"errors"
	"fmt"
	"math"
)

const (
	AnchorAbove  = "above"
	AnchorBelow  = "below"
	AnchorLeft   = "left"
	AnchorRight  = "right"
	AnchorCursor = "cursor"
)

type AnchorSpec struct {
	TargetID         string
	Placement        string
	OffsetX, OffsetY int
	Flip, Clamp      bool
}

func ParseAnchor(value any) (AnchorSpec, error) {
	props, ok := value.(map[string]any)
	if !ok {
		return AnchorSpec{}, errors.New("anchor must be an object")
	}
	spec := AnchorSpec{Placement: AnchorBelow, Flip: true, Clamp: true}
	for key, value := range props {
		switch key {
		case "target", "target_id":
			id, ok := value.(string)
			if !ok || id == "" || len(id) > MaxIDBytes || spec.TargetID != "" {
				return AnchorSpec{}, errors.New("anchor requires one valid target ID")
			}
			spec.TargetID = id
		case "placement":
			value, _ := value.(string)
			switch value {
			case AnchorAbove, AnchorBelow, AnchorLeft, AnchorRight, AnchorCursor:
				spec.Placement = value
			default:
				return AnchorSpec{}, errors.New("invalid anchor placement")
			}
		case "offset_x", "offset_y":
			offset, ok := FloatVal(value)
			if !ok || !Finite(offset) || math.Abs(offset) > 1e6 || math.Trunc(offset) != offset {
				return AnchorSpec{}, fmt.Errorf("invalid anchor %s", key)
			}
			if key == "offset_x" {
				spec.OffsetX = int(offset)
			} else {
				spec.OffsetY = int(offset)
			}
		case "flip", "clamp":
			flag, ok := value.(bool)
			if !ok {
				return AnchorSpec{}, fmt.Errorf("anchor %s must be boolean", key)
			}
			if key == "flip" {
				spec.Flip = flag
			} else {
				spec.Clamp = flag
			}
		default:
			return AnchorSpec{}, fmt.Errorf("unknown anchor property %q", key)
		}
	}
	if spec.TargetID == "" {
		return AnchorSpec{}, errors.New("anchor requires a target ID")
	}
	return spec, nil
}
