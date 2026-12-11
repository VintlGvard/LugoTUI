package text

import (
	"unicode"
	"unicode/utf8"
)

const (
	diffTokenLimit = 64
	diffLineLimit  = 2048
	diffWorkLimit  = 1 << 20
)

type DiffSpan struct{ Start, End uint32 }

type diffToken struct {
	text  string
	start int
}

func (d *DiffDocument) Intraline(line int) []DiffSpan {
	l := d.Lines[line]
	return d.changes[l.firstChange:l.endChange:l.endChange]
}

func (d *DiffDocument) indexIntraline() {
	var left, right [diffTokenLimit]diffToken
	remaining := diffWorkLimit
	for i := 0; i < len(d.Lines) && remaining > 0; {
		if d.Lines[i].Kind != SyntaxDiffRemove {
			i++
			continue
		}
		mid, end := d.ChangeRun(i)
		for j := 0; j < min(mid-i, end-mid) && remaining > 0; j++ {
			a, b := d.LineText(i + j)[1:], d.LineText(mid + j)[1:]
			if a == b || len(a) > diffLineLimit || len(b) > diffLineLimit {
				continue
			}
			remaining -= len(a) + len(b)
			n, leftOK := diffTokens(a, &left)
			m, rightOK := diffTokens(b, &right)
			if !leftOK || !rightOK || n*m > remaining {
				continue
			}
			remaining -= n * m
			keepA, keepB := matchingDiffTokens(left[:n], right[:m])
			d.appendChanges(i+j, left[:n], keepA)
			d.appendChanges(mid+j, right[:m], keepB)
		}
		i = end
	}
}

func diffTokens(line string, tokens *[diffTokenLimit]diffToken) (int, bool) {
	count := 0
	for i := 0; i < len(line); count++ {
		if count == len(tokens) {
			return 0, false
		}
		n := syntaxWordSize(line[i:])
		if n == 0 {
			n = diffSeparatorSize(line[i:])
		}
		tokens[count] = diffToken{text: line[i : i+n], start: i}
		i += n
	}
	return count, true
}

func diffSeparatorSize(s string) int {
	r, n := utf8.DecodeRuneInString(s)
	if !unicode.IsSpace(r) {
		return n
	}
	for n < len(s) {
		r, w := utf8.DecodeRuneInString(s[n:])
		if !unicode.IsSpace(r) {
			break
		}
		n += w
	}
	return n
}

func matchingDiffTokens(left, right []diffToken) (keepLeft, keepRight uint64) {
	var lengths [(diffTokenLimit + 1) * (diffTokenLimit + 1)]uint8
	stride := len(right) + 1
	for i := len(left) - 1; i >= 0; i-- {
		for j := len(right) - 1; j >= 0; j-- {
			cell := i*stride + j
			if left[i].text == right[j].text {
				lengths[cell] = 1 + lengths[cell+stride+1]
			} else {
				lengths[cell] = max(lengths[cell+stride], lengths[cell+1])
			}
		}
	}
	for i, j := 0, 0; i < len(left) && j < len(right); {
		switch {
		case left[i].text == right[j].text:
			keepLeft |= uint64(1) << i
			keepRight |= uint64(1) << j
			i++
			j++
		case lengths[(i+1)*stride+j] >= lengths[i*stride+j+1]:
			i++
		default:
			j++
		}
	}
	return
}

func (d *DiffDocument) appendChanges(line int, tokens []diffToken, matched uint64) {
	row := &d.Lines[line]
	first := len(d.changes)
	for i, token := range tokens {
		if matched&(uint64(1)<<i) != 0 {
			continue
		}
		start := row.Offset + 1 + uint32(token.start)
		end := start + uint32(len(token.text))
		last := len(d.changes) - 1
		if last >= first && d.changes[last].End == start {
			d.changes[last].End = end
		} else {
			d.changes = append(d.changes, DiffSpan{start, end})
		}
	}
	row.firstChange, row.endChange = uint32(first), uint32(len(d.changes))
}
