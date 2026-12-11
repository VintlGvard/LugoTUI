package text

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type SyntaxKind uint8

const (
	SyntaxPlain SyntaxKind = iota
	SyntaxKeyword
	SyntaxString
	SyntaxComment
	SyntaxNumber
	SyntaxType
	SyntaxFunction
	SyntaxDiffAdd
	SyntaxDiffRemove
	SyntaxDiffContext
	SyntaxDiffHeader
	SyntaxDiffHunk
	syntaxKindCount
)

type SyntaxToken struct {
	Start, End int
	Kind       SyntaxKind
}

type SyntaxHighlighter interface {
	Highlight(source string, yield func(SyntaxToken) bool)
}

type SyntaxPalette [syntaxKindCount]core.Style

func NewSyntaxPalette(theme core.Theme) SyntaxPalette {
	theme = core.ResolveThemeTokens(theme)
	var palette SyntaxPalette
	for k := SyntaxKeyword; k < syntaxKindCount; k++ {
		palette[k] = k.style(theme)
	}
	return palette
}

func (k SyntaxKind) Style(theme core.Theme) core.Style {
	return k.style(core.ResolveThemeTokens(theme))
}

func (k SyntaxKind) style(theme core.Theme) core.Style {
	s := core.NewStyle()
	switch k {
	case SyntaxKeyword:
		return s.FG(theme.SyntaxKeyword)
	case SyntaxString:
		return s.FG(theme.SyntaxString)
	case SyntaxComment:
		return s.FG(theme.SyntaxComment)
	case SyntaxNumber:
		return s.FG(theme.SyntaxNumber)
	case SyntaxType:
		return s.FG(theme.SyntaxType)
	case SyntaxFunction:
		return s.FG(theme.SyntaxFunction)
	case SyntaxDiffAdd:
		return s.FG(theme.DiffAddForeground).BG(theme.DiffAddBackground)
	case SyntaxDiffRemove:
		return s.FG(theme.DiffRemoveForeground).BG(theme.DiffRemoveBackground)
	case SyntaxDiffContext:
		return s.FG(theme.DiffContextForeground)
	case SyntaxDiffHeader:
		return s.FG(theme.InfoForeground).Bold(true)
	case SyntaxDiffHunk:
		return s.FG(theme.AccentForeground).Bold(true)
	default:
		return s
	}
}

type builtinSyntax uint8

const (
	syntaxUnknown builtinSyntax = iota
	syntaxGo
	syntaxLua
	syntaxJSON
	syntaxYAML
	syntaxBash
	syntaxPython
	syntaxJS
	syntaxTS
	syntaxSQL
	syntaxDiff
)

func NewSyntaxHighlighter(language string) SyntaxHighlighter {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "go", "golang":
		return syntaxGo
	case "lua":
		return syntaxLua
	case "json":
		return syntaxJSON
	case "yaml", "yml":
		return syntaxYAML
	case "bash", "sh", "shell":
		return syntaxBash
	case "python", "py":
		return syntaxPython
	case "javascript", "js", "jsx":
		return syntaxJS
	case "typescript", "ts", "tsx":
		return syntaxTS
	case "sql":
		return syntaxSQL
	case "diff", "patch":
		return syntaxDiff
	default:
		return syntaxUnknown
	}
}

func (l builtinSyntax) Highlight(source string, yield func(SyntaxToken) bool) {
	if l == syntaxUnknown {
		return
	}
	if l == syntaxDiff {
		highlightDiff(source, yield)
		return
	}
	spec := syntaxSpecs[l]
	for i := 0; i < len(source); {
		size, kind := spec.token(source, i)
		end := i + size
		if kind != SyntaxPlain && !yield(SyntaxToken{Start: i, End: end, Kind: kind}) {
			return
		}
		i = end
	}
}

type syntaxSpec struct {
	words        map[string]SyntaxKind
	lineComment  string
	blockComment bool
	luaBrackets  bool
	yamlScalars  bool
	backticks    bool
	rawBacktick  bool
	singleQuote  bool
	rawSingle    bool
	tripleQuotes bool
	multiline    bool
	doubledQuote bool
	functions    bool
	foldWords    bool
}

func (s syntaxSpec) token(source string, start int) (int, SyntaxKind) {
	tail := source[start:]
	b := tail[0]
	switch {
	case s.lineComment != "" && strings.HasPrefix(tail, s.lineComment):
		if s.luaBrackets {
			if n := luaBracketSize(tail[2:]); n != 0 {
				return 2 + n, SyntaxComment
			}
		}
		return syntaxLineEnd(tail), SyntaxComment
	case s.blockComment && strings.HasPrefix(tail, "/*"):
		if n := strings.Index(tail[2:], "*/"); n >= 0 {
			return n + 4, SyntaxComment
		}
		return len(tail), SyntaxComment
	case b == '[' && s.luaBrackets:
		if n := luaBracketSize(tail); n != 0 {
			return n, SyntaxString
		}
	case b == '"' || b == '\'' && s.singleQuote || b == '`' && s.backticks:
		return s.quotedSize(tail), SyntaxString
	case s.yamlScalars && (b == '|' || b == '>'):
		if n := yamlScalarSize(source, start); n > 0 {
			return n, SyntaxString
		}
	}
	if n := syntaxNumberSize(tail); n > 0 {
		return n, SyntaxNumber
	}
	if n := syntaxWordSize(tail); n > 0 {
		return n, s.wordKind(tail[:n], tail[n:])
	}
	_, size := utf8.DecodeRuneInString(tail)
	return size, SyntaxPlain
}

func (s syntaxSpec) wordKind(word, after string) SyntaxKind {
	kind := s.words[word]
	if kind == SyntaxPlain && s.foldWords && len(word) < 32 {
		var lower [32]byte
		for i := range len(word) {
			b := word[i]
			if b >= 'A' && b <= 'Z' {
				b |= 'a' - 'A'
			}
			lower[i] = b
		}
		kind = s.words[string(lower[:len(word)])]
	}
	if !s.functions && !s.yamlScalars {
		return kind
	}
	after = strings.TrimLeft(after, " \t")
	if s.yamlScalars && len(after) > 0 && after[0] == ':' {
		return SyntaxType
	}
	if kind == SyntaxPlain && s.functions && len(after) > 0 && after[0] == '(' {
		return SyntaxFunction
	}
	return kind
}

func syntaxLineEnd(input string) int {
	if i := strings.IndexByte(input, '\n'); i >= 0 {
		return i
	}
	return len(input)
}

func syntaxWordSize(input string) int {
	for i := 0; i < len(input); {
		b := input[i]
		if b < utf8.RuneSelf {
			if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_' || b == '$' || asciiDigit(b) {
				i++
				continue
			}
			return i
		}
		r, size := utf8.DecodeRuneInString(input[i:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) {
			return i
		}
		i += size
	}
	return len(input)
}
