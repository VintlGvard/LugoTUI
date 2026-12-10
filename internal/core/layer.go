package core

import "strings"

type Layer string

const (
	LayerBase     Layer = "base"
	LayerPopup    Layer = "popup"
	LayerDialog   Layer = "dialog"
	LayerToast    Layer = "toast"
	LayerCritical Layer = "critical"
)

func LayerRank(s string) (int, bool) {
	switch Layer(strings.ToLower(strings.TrimSpace(s))) {
	case LayerBase:
		return 0, true
	case LayerPopup:
		return 1, true
	case LayerDialog:
		return 2, true
	case LayerToast:
		return 3, true
	case LayerCritical:
		return 4, true
	default:
		return 0, false
	}
}

func ValidLayer(s string) bool {
	_, ok := LayerRank(s)
	return ok
}
