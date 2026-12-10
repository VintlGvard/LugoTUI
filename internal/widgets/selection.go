package widgets

type TextSelectionSource struct {
	text          string
	width, height int
	wrap          bool
}

func (s TextSelectionSource) Captured() bool {
	return s.width > 0 && s.height > 0
}

func (s TextSelectionSource) Fits(n *Node) bool {
	cr := ContentRect(n)
	return !s.Captured() || s.width == cr.W && s.height == cr.H
}

func (c *Context) CaptureTextSelection(n *Node) {
	cr := ContentRect(n)
	if cr.W > 0 && cr.H > 0 {
		c.SelectionSource = TextSelectionSource{c.selectionText(n), cr.W, cr.H, Str(n, "wrap", "") != "none"}
	}
}

func (c *Context) ClearTextSelection() {
	c.Selection.Clear()
	c.SelectionSource = TextSelectionSource{}
}

func (c *Context) ValidTextSelection(n *Node) bool {
	if n == nil || n.Type != "text" || !c.Selection.Active || c.Selection.NodeID != n.ID || n.ID == "" ||
		!Flag(n, "selectable") || Flag(n, "disabled") || Hidden(n) || IsSensitiveNode(n) {
		return false
	}
	source := c.SelectionSource
	if !source.Captured() {
		return c.Selection.ValidFor(n.ID, c.Revision)
	}
	return source.wrap == (Str(n, "wrap", "") != "none") && source.text == c.selectionText(n)
}

func (c *Context) selectionText(n *Node) string {
	if _, ok := n.Props["spans"].([]any); ok {
		return PlainText(n)
	}
	return c.Text(n)
}
