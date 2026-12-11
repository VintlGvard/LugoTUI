package tui

import "github.com/VintlGvard/LugoTUI/internal/text"

type (
	SyntaxHighlighter = text.SyntaxHighlighter
	SyntaxToken       = text.SyntaxToken
	SyntaxKind        = text.SyntaxKind
)

const (
	SyntaxPlain       = text.SyntaxPlain
	SyntaxKeyword     = text.SyntaxKeyword
	SyntaxString      = text.SyntaxString
	SyntaxComment     = text.SyntaxComment
	SyntaxNumber      = text.SyntaxNumber
	SyntaxType        = text.SyntaxType
	SyntaxFunction    = text.SyntaxFunction
	SyntaxDiffAdd     = text.SyntaxDiffAdd
	SyntaxDiffRemove  = text.SyntaxDiffRemove
	SyntaxDiffContext = text.SyntaxDiffContext
	SyntaxDiffHeader  = text.SyntaxDiffHeader
	SyntaxDiffHunk    = text.SyntaxDiffHunk
)

func NewSyntaxHighlighter(language string) SyntaxHighlighter {
	return text.NewSyntaxHighlighter(language)
}
