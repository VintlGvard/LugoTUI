package text

import (
	"strconv"
	"strings"
)

type DiffDocument struct {
	Source    string
	Lines     []DiffLine
	Hunks     []DiffHunk
	MaxNumber int
	changes   []DiffSpan
}

type DiffLine struct {
	Offset, Old, New       uint32
	firstChange, endChange uint32
	Kind                   SyntaxKind
	Hidden                 bool
}

type DiffHunk struct{ Start, End int }

func ParseDiff(source string) *DiffDocument {
	doc := &DiffDocument{Source: source, Lines: make([]DiffLine, 0, 1+strings.Count(source, "\n"))}
	var scanner diffScanner
	offset := 0
	for line := range strings.SplitSeq(source, "\n") {
		record, inHunk := scanner.scan(strings.TrimSuffix(line, "\r"))
		record.Offset = uint32(offset)
		index := len(doc.Lines)
		doc.Lines = append(doc.Lines, record)
		doc.MaxNumber = max(doc.MaxNumber, int(record.Old), int(record.New))
		switch {
		case record.Kind == SyntaxDiffHunk:
			doc.Hunks = append(doc.Hunks, DiffHunk{index, index + 1})
		case inHunk:
			doc.Hunks[len(doc.Hunks)-1].End = index + 1
		}
		offset += len(line) + 1
	}
	doc.indexIntraline()
	return doc
}

func (d *DiffDocument) LineText(i int) string {
	end := len(d.Source)
	if i+1 < len(d.Lines) {
		end = int(d.Lines[i+1].Offset) - 1
	}
	return strings.TrimSuffix(d.Source[int(d.Lines[i].Offset):end], "\r")
}

func (d *DiffDocument) ChangeRun(start int) (removedEnd, end int) {
	removedEnd = start
	for removedEnd < len(d.Lines) && d.Lines[removedEnd].Kind == SyntaxDiffRemove {
		removedEnd++
	}
	end = removedEnd
	for end < len(d.Lines) && d.Lines[end].Kind == SyntaxDiffAdd {
		end++
	}
	return removedEnd, end
}

type diffScanner struct {
	old, new, oldLeft, newLeft uint32
	binary, afterBody          bool
}

func (s *diffScanner) scan(line string) (DiffLine, bool) {
	if strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "Index: ") {
		*s = diffScanner{}
	}
	if s.binary {
		return DiffLine{Hidden: true}, false
	}
	inHunk := s.oldLeft > 0 || s.newLeft > 0
	kind := diffLineSyntax(line, inHunk)
	afterBody := s.afterBody
	s.afterBody = false
	if kind == SyntaxDiffHunk {
		old, oldLeft, newLine, newLeft, ok := diffHunkRanges(line)
		s.old, s.oldLeft, s.new, s.newLeft = old, oldLeft, newLine, newLeft
		if !ok {
			s.oldLeft, s.newLeft = 0, 0
			return DiffLine{}, false
		}
		return DiffLine{Kind: kind}, false
	}
	if kind == SyntaxComment && afterBody {
		return DiffLine{Kind: kind}, true
	}
	if item, ok := s.body(kind); ok {
		s.afterBody = true
		return item, true
	}
	s.oldLeft, s.newLeft = 0, 0
	s.binary = line == "GIT binary patch"
	if kind == SyntaxDiffHeader || kind == SyntaxComment {
		return DiffLine{Kind: kind}, false
	}
	return DiffLine{}, false
}

func (s *diffScanner) body(kind SyntaxKind) (DiffLine, bool) {
	item := DiffLine{Kind: kind}
	old := kind == SyntaxDiffRemove || kind == SyntaxDiffContext
	newLine := kind == SyntaxDiffAdd || kind == SyntaxDiffContext
	if !old && !newLine || old && s.oldLeft == 0 || newLine && s.newLeft == 0 {
		return DiffLine{}, false
	}
	if old {
		item.Old = s.old
		s.old++
		s.oldLeft--
	}
	if newLine {
		item.New = s.new
		s.new++
		s.newLeft--
	}
	return item, true
}

func diffHunkRanges(line string) (old, oldCount, newLine, newCount uint32, ok bool) {
	line, ok = strings.CutPrefix(line, "@@ -")
	if !ok {
		return
	}
	left, right, found := strings.Cut(line, " +")
	if !found {
		return 0, 0, 0, 0, false
	}
	right, label, found := strings.Cut(right, " @@")
	if !found || label != "" && label[0] != ' ' && label[0] != '\t' {
		return 0, 0, 0, 0, false
	}
	old, oldCount, leftOK := diffRange(left)
	newLine, newCount, rightOK := diffRange(right)
	return old, oldCount, newLine, newCount, leftOK && rightOK
}

func diffRange(s string) (start, count uint32, ok bool) {
	const maxNumber = 1<<31 - 1
	first, length, hasLength := strings.Cut(s, ",")
	value, err := strconv.ParseUint(first, 10, 31)
	if err != nil {
		return 0, 0, false
	}
	n := uint64(1)
	if hasLength {
		n, err = strconv.ParseUint(length, 10, 31)
		if err != nil {
			return 0, 0, false
		}
	}
	return uint32(value), uint32(n), n == 0 || value != 0 && value+n-1 <= maxNumber
}
