package core

import (
	"errors"
	"slices"
	"strings"
)

const SlotType = "slot"
const slotIDPrefix = "slot."

var slotLayoutProps = []string{
	"width", "height", "min_width", "min_height", "max_width", "max_height",
	"grow", "shrink", "basis", "align", "align_self", "justify",
	"padding", "padding_top", "padding_right", "padding_bottom", "padding_left", "padding_x", "padding_y", "padding_horizontal", "padding_vertical",
	"margin", "margin_top", "margin_right", "margin_bottom", "margin_left", "margin_x", "margin_y", "margin_horizontal", "margin_vertical",
	"position", "top", "right", "bottom", "left", "z_index", "hidden",
	"anchor", "layer", "portal",
}

func IsSlotLayoutProp(key string) bool { return slices.Contains(slotLayoutProps, key) }

func SlotID(name string) (string, error) {
	if !validSlotName(name) {
		return "", errors.New("slot name must be 1–123 bytes: ASCII letters, digits, '_' or '-'")
	}
	return slotIDPrefix + name, nil
}

func SlotName(id string) (string, bool) {
	name, ok := strings.CutPrefix(id, slotIDPrefix)
	return name, ok && validSlotName(name)
}

func validSlotName(name string) bool {
	if len(name) == 0 || len(name) > MaxIDBytes-len(slotIDPrefix) {
		return false
	}
	for i := range len(name) {
		c := name[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
