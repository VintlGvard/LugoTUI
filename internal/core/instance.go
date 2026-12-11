package core

type Instance struct {
	LayoutText          string
	LastPropText        string
	LayoutDigest        uint64
	BoundTextDigest     uint64
	IntrinsicCache      [2]float64
	MeasuredWidth       int
	MeasuredHeightCache float64
	ScrollExtent        int
	ScrollExtentX       int
	PopupOwner          string
	CustomCursorX       int
	CustomCursorY       int
	LinesCacheText      string
	LinesCacheWidth     int
	LinesCacheLimit     int
	LinesCacheData      any
	ViewportMeasure     any
	LayoutBound         bool
	FormDisplay         bool
	IntrinsicValid      bool
	MeasuredValid       bool
	Scrollbar           bool
	AnchorUnresolved    bool
	LayoutInactive      bool
	TooltipReachable    bool
	PopupFilter         bool
	CustomCursorSet     bool
	LinesCacheWrap      bool
	LinesCacheValid     bool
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
