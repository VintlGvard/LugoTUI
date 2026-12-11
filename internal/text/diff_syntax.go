package text

import "strings"

func diffLineSyntax(line string, inHunk bool) SyntaxKind {
	switch {
	case strings.HasPrefix(line, "@@ "):
		return SyntaxDiffHunk
	case strings.HasPrefix(line, "diff --git "), strings.HasPrefix(line, "Index: "), strings.HasPrefix(line, "Binary files "),
		strings.HasPrefix(line, "GIT binary patch"), strings.HasPrefix(line, "index "),
		!inHunk && (strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ")):
		return SyntaxDiffHeader
	case strings.HasPrefix(line, "\\ No newline at end of file"):
		return SyntaxComment
	case strings.HasPrefix(line, "+"):
		return SyntaxDiffAdd
	case strings.HasPrefix(line, "-"):
		return SyntaxDiffRemove
	case strings.HasPrefix(line, " ") && inHunk:
		return SyntaxDiffContext
	default:
		return SyntaxPlain
	}
}

func highlightDiff(source string, yield func(SyntaxToken) bool) {
	start := 0
	var scanner diffScanner
	for line := range strings.SplitSeq(source, "\n") {
		row, _ := scanner.scan(strings.TrimSuffix(line, "\r"))
		end := start + len(line)
		if row.Kind != SyntaxPlain && !yield(SyntaxToken{Start: start, End: end, Kind: row.Kind}) {
			return
		}
		start = end + 1
	}
}
