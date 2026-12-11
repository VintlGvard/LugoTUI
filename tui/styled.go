package tui

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

type (
	StyledSpan     = core.StyledSpan
	StyledLine     = core.StyledLine
	StyledDocument = core.StyledDocument
)

func NewStyledDocument(lines ...StyledLine) (StyledDocument, error) {
	return core.NewStyledDocument(lines...)
}

func WrapStyledLines(document StyledDocument, width int) []StyledLine {
	return text.WrapStyledLines(document, width)
}
