package text

import "sort"

type SyntaxRanges []syntaxRange

type syntaxRange struct {
	start, end uint32
	kind       SyntaxKind
}

func CompileSyntax(source, language string) SyntaxRanges {
	var ranges SyntaxRanges
	NewSyntaxHighlighter(language).Highlight(source, func(token SyntaxToken) bool {
		ranges = append(ranges, syntaxRange{uint32(token.Start), uint32(token.End), token.Kind})
		return true
	})
	return ranges
}

func (r SyntaxRanges) At(offset, sourceLen int) (SyntaxKind, int) {
	i := sort.Search(len(r), func(i int) bool { return int(r[i].end) > offset })
	if i == len(r) {
		return SyntaxPlain, sourceLen
	}
	if token := r[i]; offset >= int(token.start) {
		return token.kind, int(token.end)
	}
	return SyntaxPlain, int(r[i].start)
}
