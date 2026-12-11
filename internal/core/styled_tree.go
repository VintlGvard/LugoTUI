package core

import (
	"strings"
	"sync"
)

type styledTree struct {
	left, right    StyledDocument
	length, height int
	styled         bool
	once           sync.Once
	plain          string
}

const StyledBlockSeparator = "\n\n"

func (d StyledDocument) SplitBlocks() (left, right StyledDocument, ok bool) {
	if d.data != nil && d.data.tree != nil {
		return d.data.tree.left, d.data.tree.right, true
	}
	return StyledDocument{}, StyledDocument{}, false
}

func (d StyledDocument) TextLen() int {
	if d.data == nil {
		return 0
	}
	if tree := d.data.tree; tree != nil {
		return tree.length
	}
	return len(d.data.text)
}

func (d StyledDocument) LineCount() int {
	if d.data == nil {
		return 1
	}
	return d.data.lines
}

func (d StyledDocument) LineStart(line int) int {
	if line <= 0 {
		return 0
	}
	if line >= d.LineCount() {
		return d.TextLen()
	}
	if t := d.data.tree; t != nil {
		count, end := t.left.LineCount(), t.left.TextLen()
		if line < count {
			return t.left.LineStart(line)
		}
		if line == count {
			return end + 1
		}
		return end + len(StyledBlockSeparator) + t.right.LineStart(line-count-1)
	}
	offset := 0
	for range line {
		offset += strings.IndexByte(d.data.text[offset:], '\n') + 1
	}
	return offset
}

func (d StyledDocument) height() int {
	if d.data != nil && d.data.tree != nil {
		return d.data.tree.height
	}
	return 0
}

func (t *styledTree) plainText() string {
	t.once.Do(func() {
		var b strings.Builder
		b.Grow(t.length)
		t.left.writePlain(&b)
		b.WriteString(StyledBlockSeparator)
		t.right.writePlain(&b)
		t.plain = b.String()
	})
	return t.plain
}

func (d StyledDocument) writePlain(b *strings.Builder) {
	if d.data.tree == nil {
		b.WriteString(d.data.text)
		return
	}
	d.data.tree.left.writePlain(b)
	b.WriteString(StyledBlockSeparator)
	d.data.tree.right.writePlain(b)
}

func (d StyledDocument) TextRange(start, end int) string {
	if start >= end {
		return ""
	}
	if d.data.tree == nil {
		return d.data.text[start:end]
	}
	t := d.data.tree
	leftEnd := t.left.TextLen()
	rightStart := leftEnd + len(StyledBlockSeparator)
	if end <= leftEnd {
		return t.left.TextRange(start, end)
	}
	if start >= rightStart {
		return t.right.TextRange(start-rightStart, end-rightStart)
	}
	return t.left.TextRange(start, min(end, leftEnd)) +
		StyledBlockSeparator[max(0, start-leftEnd):min(len(StyledBlockSeparator), end-leftEnd)] +
		t.right.TextRange(max(0, start-rightStart), end-rightStart)
}

func (t *styledTree) spanAt(offset int) (Style, int) {
	length := t.left.TextLen()
	if offset < length {
		return t.left.SpanAt(offset)
	}
	length += len(StyledBlockSeparator)
	if offset < length {
		return Style{}, length
	}
	style, end := t.right.SpanAt(offset - length)
	return style, length + end
}

func JoinStyledBlocks(left, right StyledDocument) StyledDocument {
	if left.TextLen() == 0 {
		return right
	}
	if right.TextLen() == 0 {
		return left
	}
	if left.height() > right.height()+1 {
		tree := left.data.tree
		return balanceStyled(tree.left, JoinStyledBlocks(tree.right, right))
	}
	if right.height() > left.height()+1 {
		tree := right.data.tree
		return balanceStyled(JoinStyledBlocks(left, tree.left), tree.right)
	}
	return styledBranch(left, right)
}

func balanceStyled(left, right StyledDocument) StyledDocument {
	if left.height() > right.height()+1 {
		tree := left.data.tree
		if tree.left.height() >= tree.right.height() {
			return styledBranch(tree.left, styledBranch(tree.right, right))
		}
		middle := tree.right.data.tree
		return styledBranch(styledBranch(tree.left, middle.left), styledBranch(middle.right, right))
	}
	if right.height() > left.height()+1 {
		tree := right.data.tree
		if tree.right.height() >= tree.left.height() {
			return styledBranch(styledBranch(left, tree.left), tree.right)
		}
		middle := tree.left.data.tree
		return styledBranch(styledBranch(left, middle.left), styledBranch(middle.right, tree.right))
	}
	return styledBranch(left, right)
}

func styledBranch(left, right StyledDocument) StyledDocument {
	tree := &styledTree{
		left: left, right: right,
		length: left.TextLen() + len(StyledBlockSeparator) + right.TextLen(),
		height: 1 + max(left.height(), right.height()),
		styled: left.HasStyles() || right.HasStyles(),
	}
	return StyledDocument{&styledData{
		tree: tree, byteSize: left.ByteSize() + len(StyledBlockSeparator) + right.ByteSize(),
		lines: left.LineCount() + 1 + right.LineCount(),
	}}
}
