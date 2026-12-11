package widgets

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

type viewportInput struct {
	source, language string
	rich, code, diff bool
	blocks           core.StyledDocument
}

type viewportFormat struct {
	input  viewportInput
	source string
	tokens text.SyntaxRanges
	diff   *text.DiffDocument
}

func viewportInputFor(n *Node) viewportInput {
	input := viewportInput{source: n.Cache.LastPropText}
	if n.Cache.LayoutBound {
		input.source = n.Cache.LayoutText
	}
	_, input.diff = DiffViewportMode(n)
	if !input.diff {
		input.language, input.code = CodeLanguage(n)
	}
	if styled, rich := RichViewportDocument(n); rich {
		input.rich = true
		if _, _, joined := styled.SplitBlocks(); joined && !input.code && !input.diff {
			input.blocks = styled
		} else {
			input.source = styled.PlainText()
		}
	}
	return input
}

func prepareFormattedViewport(input viewportInput, old *ViewportProjection) *viewportFormat {
	var previous *viewportFormat
	if old != nil {
		previous = old.format
	}
	if previous != nil && previous.input == input {
		return previous
	}
	formatted := &viewportFormat{input: input, source: input.source}
	if !input.rich {
		if previous != nil && !previous.input.rich && previous.input.source == input.source {
			formatted.source = previous.source
		} else {
			formatted.source = text.SanitizeSource(input.source).PlainText()
		}
		if input.code {
			if previous != nil && previous.input.code && !previous.input.rich && previous.input.language == input.language && previous.source == formatted.source {
				formatted.tokens = previous.tokens
			} else {
				formatted.tokens = text.CompileSyntax(formatted.source, input.language)
			}
		}
	}
	if input.diff {
		if previous != nil && previous.diff != nil && previous.source == formatted.source {
			formatted.diff = previous.diff
		} else {
			formatted.diff = text.ParseDiff(formatted.source)
		}
	}
	return formatted
}

func CodeLanguage(n *Node) (string, bool) {
	if n == nil || n.Type != "viewport" {
		return "", false
	}
	if _, diff := n.Props["diff_mode"].(string); diff {
		return "", false
	}
	language, ok := n.Props["language"].(string)
	return language, ok
}

func ViewportHeader(n *Node) (string, bool) {
	language, code := CodeLanguage(n)
	if language == "" {
		language = "plain"
	}
	return language, code && ContentRect(n).H > 1
}

func ViewportArea(n *Node) core.Rect {
	rect := ContentRect(n)
	if _, code := CodeLanguage(n); code && rect.H > 1 {
		rect.Y++
		rect.H--
	}
	return rect
}

func (p *ViewportProjection) HasSyntax() bool { return p.format != nil && len(p.format.tokens) > 0 }

func (p *ViewportProjection) SyntaxAt(offset int) (text.SyntaxKind, int) {
	return p.format.tokens.At(offset, len(p.doc.source))
}

func (p *ViewportProjection) ExpandsTabs() bool { return p.blocks != nil || p.doc.expandTabs }

func (p *ViewportProjection) CopySource(current string) (string, bool) {
	if p.doc == nil {
		return "", false
	}
	return p.doc.source, p.format != nil && p.format.input.source == current
}
