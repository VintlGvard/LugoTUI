package core

type Instance struct {
	LayoutText          string
	LayoutBound         bool
	LastPropText        string
	LayoutDigest        uint64
	BoundTextDigest     uint64
	IntrinsicCache      [2]float64
	IntrinsicValid      bool
	MeasuredWidth       int
	MeasuredHeightCache float64
	MeasuredValid       bool
	ScrollExtent        int
	ScrollExtentX       int
	Scrollbar           bool
	AnchorUnresolved    bool
	PaneInactive        bool
	PopupFilter         bool
	PopupOwner          string
	CustomCursorX       int
	CustomCursorY       int
	CustomCursorSet     bool
	LinesCacheText      string
	LinesCacheWidth     int
	LinesCacheLimit     int
	LinesCacheWrap      bool
	LinesCacheValid     bool
	LinesCacheData      any
}

func (in *Instance) ResetMeasurement() {
	in.IntrinsicValid = false
	in.MeasuredValid = false
}

func (in *Instance) InvalidateLayoutDigest() {
	in.LayoutDigest = 0
	in.BoundTextDigest = 0
	in.ResetMeasurement()
}

func (in *Instance) ResetLineCache() {
	in.LinesCacheData = nil
	in.LinesCacheValid = false
}
