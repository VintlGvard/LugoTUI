package tui

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

type (
	StyledSpan      = core.StyledSpan
	StyledLine      = core.StyledLine
	StyledDocument  = core.StyledDocument
	MarkdownOptions = text.MarkdownOptions
	MarkdownStream  = text.MarkdownStream
	MarkdownBlock   = text.MarkdownBlock
)

var (
	ErrMarkdownLimit     = text.ErrMarkdownLimit
	ErrMarkdownFinalized = text.ErrMarkdownFinalized
)

func NewStyledDocument(lines ...StyledLine) (StyledDocument, error) {
	return core.NewStyledDocument(lines...)
}

func WrapStyledLines(document StyledDocument, width int) []StyledLine {
	return text.WrapStyledLines(document, width)
}

func ParseANSI(input string) (StyledDocument, error) { return text.ParseANSI(input) }

func ParseMarkdown(input string, options ...MarkdownOptions) (StyledDocument, error) {
	return text.ParseMarkdown(input, options...)
}

func RichView(document StyledDocument) *Node { return Viewport("").Prop("document", document) }

func CodeBlock(source, language string) *Node { return Viewport(source).Prop("language", language) }

func DiffView(source string) *Node {
	return Viewport(source).DiffMode("auto").ShowLineNumbers(true).SoftWrap(true)
}
