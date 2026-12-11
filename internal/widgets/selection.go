package widgets

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type TextSelectionSource struct {
	text          string
	document      core.StyledDocument
	width, height int
	wrap          bool
	viewport      bool
	formatted     bool
	rich          bool
	lastLine      int
}

func (s TextSelectionSource) Captured() bool {
	return s.width > 0 && s.height > 0
}

func (s TextSelectionSource) Fits(n *Node) bool {
	cr := ContentRect(n)
	if s.viewport {
		return cr.W > 0 && cr.H > 0
	}
	return !s.Captured() || s.width == cr.W && s.height == cr.H
}

func (c *Context) CaptureTextSelection(n *Node) {
	cr := ContentRect(n)
	if cr.W > 0 && cr.H > 0 {
		source := TextSelectionSource{width: cr.W, height: cr.H, wrap: Str(n, "wrap", "") != "none"}
		if n.Type == "viewport" {
			source.viewport = true
			source.formatted = IsFormattedViewport(n)
			if !source.formatted {
				source.document, source.rich = RichViewportDocument(n)
			}
		}
		if !source.rich {
			source.text = c.selectionText(n)
			if source.viewport {
				source.lastLine = strings.Count(source.text, "\n")
			}
		}
		c.SelectionSource = source
	}
}

func (c *Context) ClearTextSelection() {
	c.Selection.Clear()
	c.SelectionSource = TextSelectionSource{}
}

func SelectableText(n *Node) bool {
	if n == nil || n.ID == "" || Flag(n, "disabled") || Hidden(n) || IsSensitiveNode(n) {
		return false
	}
	if n.Type == "viewport" {
		value, set := n.Props["selectable"].(bool)
		return !set || value
	}
	return n.Type == "text" && Flag(n, "selectable")
}

func (c *Context) ValidTextSelection(n *Node) bool {
	if !c.Selection.Active || !SelectableText(n) || c.Selection.NodeID != n.ID {
		return false
	}
	source := c.SelectionSource
	if !source.Captured() {
		return c.Selection.ValidFor(n.ID, c.Revision)
	}
	if source.viewport != (n.Type == "viewport") {
		return false
	}
	if document, rich := RichViewportDocument(n); source.rich || rich && !IsFormattedViewport(n) {
		return source.rich && rich && !IsFormattedViewport(n) && c.sameRichSelection(source.document, document)
	}
	current := c.selectionText(n)
	if source.viewport {
		if source.formatted != IsFormattedViewport(n) {
			return false
		}
		if source.text == current {
			return true
		}
		if source.formatted {
			return false
		}
		_, end := c.Selection.Normalized()
		return strings.HasPrefix(current, source.text) && (end.Line < source.lastLine ||
			strings.HasSuffix(source.text, "\n") || strings.HasPrefix(current[len(source.text):], "\n") && !strings.HasSuffix(source.text, "\r"))
	}
	return source.wrap == (Str(n, "wrap", "") != "none") && source.text == current
}

func (c *Context) sameRichSelection(old, current core.StyledDocument) bool {
	if old == current {
		return true
	}
	start, end := c.Selection.Normalized()
	if end.Line >= current.LineCount() || current.TextLen() == 0 {
		return false
	}
	from, to := old.LineStart(start.Line), old.LineStart(end.Line+1)
	nextFrom, nextTo := current.LineStart(start.Line), current.LineStart(end.Line+1)
	if end.Line < old.LineCount()-1 {
		to--
	}
	if end.Line < current.LineCount()-1 {
		nextTo--
	}
	return to-from == nextTo-nextFrom && old.TextRange(from, to) == current.TextRange(nextFrom, nextTo)
}

func (c *Context) AdvanceTextSelectionSource(n *Node) {
	if !c.SelectionSource.viewport {
		return
	}
	if c.SelectionSource.rich {
		c.SelectionSource.document, _ = RichViewportDocument(n)
		return
	}
	current := c.Text(n)
	previous := c.SelectionSource.text
	if current != previous {
		c.SelectionSource.lastLine += strings.Count(current[len(previous):], "\n")
	}
	c.SelectionSource.text = current
}

func (c *Context) StartTextSelectionAt(n *Node, x, y int) bool {
	if !SelectableText(n) {
		return false
	}
	if n.Type == "viewport" {
		vp := CachedViewport(c.State[n.ID])
		if vp == nil {
			return false
		}
		body := ViewportBody(n, vp)
		clip := body.Intersect(n.Clip)
		if x < clip.X || x >= clip.X+clip.W || y < clip.Y || y >= clip.Y+clip.H {
			return false
		}
		if vp.diff != nil && vp.DiffFoldLabel(c.State[n.ID].Scroll+y-body.Y) != "" {
			return false
		}
	}
	pos := c.TextSelectionPosition(n, x, y)
	c.Selection = core.SelectionState{NodeID: n.ID, Revision: c.Revision, Range: core.TextRange{Anchor: pos, Focus: pos}, Active: true}
	return true
}

func (c *Context) TextSelectionPosition(n *Node, x, y int) core.TextPos {
	if n.Type != "viewport" {
		return TextPositionAt(n, c.Text(n), ContentRect(n), x, y)
	}
	st := c.State[n.ID]
	if vp := CachedViewport(st); vp != nil {
		body := ViewportBody(n, vp)
		clip := body.Intersect(n.Clip)
		if clip.W > 0 && clip.H > 0 {
			return vp.PositionAt(body, st, min(clip.X+clip.W, max(clip.X, x)), min(clip.Y+clip.H-1, max(clip.Y, y)))
		}
	}
	return c.Selection.Range.Focus
}

func (c *Context) SelectedNodeText(n *Node) string {
	if c.Selection.Empty() || !c.ValidTextSelection(n) {
		return ""
	}
	if n.Type == "viewport" {
		if vp := CachedViewport(c.State[n.ID]); vp != nil {
			return vp.CopyText(c.Selection.Range)
		}
		return ""
	}
	return ExtractSelectedText(n, c.Text(n), ContentRect(n), c.Selection.Range)
}

func (c *Context) selectionText(n *Node) string {
	if _, ok := n.Props["spans"].([]any); ok && n.Type == "text" {
		return PlainText(n)
	}
	return c.Text(n)
}
