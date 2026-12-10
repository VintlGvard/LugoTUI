package core

type Instance struct {
	LayoutText          string
	LayoutBound         bool
	LastPropText        string
	IntrinsicCache      [2]float64
	IntrinsicValid      bool
	MeasuredWidth       int
	MeasuredHeightCache float64
	MeasuredValid       bool
	ScrollExtent        int
	ScrollExtentX       int
	Scrollbar           bool
	AnchorUnresolved    bool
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

func (in *Instance) ResetLineCache() {
	in.LinesCacheData = nil
	in.LinesCacheValid = false
}
