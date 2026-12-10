package core

type MouseAction string

const (
	MousePress   MouseAction = "press"
	MouseRelease MouseAction = "release"
	MouseDrag    MouseAction = "drag"
	MouseMove    MouseAction = "move"
	MouseWheel   MouseAction = "wheel"
)

type MouseButton string

const (
	MouseNone       MouseButton = "none"
	MouseLeft       MouseButton = "left"
	MouseMiddle     MouseButton = "middle"
	MouseRight      MouseButton = "right"
	MouseWheelUp    MouseButton = "wheel_up"
	MouseWheelDown  MouseButton = "wheel_down"
	MouseWheelLeft  MouseButton = "wheel_left"
	MouseWheelRight MouseButton = "wheel_right"
)

type MouseEvent struct {
	X      int
	Y      int
	LocalX int
	LocalY int
	Button MouseButton
	Action MouseAction
	Ctrl   bool
	Alt    bool
	Shift  bool
	Clicks int
}

func (e MouseEvent) Payload(nodeID string) map[string]any {
	return map[string]any{
		"id":      nodeID,
		"x":       e.X,
		"y":       e.Y,
		"local_x": e.LocalX,
		"local_y": e.LocalY,
		"button":  string(e.Button),
		"action":  string(e.Action),
		"ctrl":    e.Ctrl,
		"alt":     e.Alt,
		"shift":   e.Shift,
		"clicks":  e.Clicks,
	}
}
