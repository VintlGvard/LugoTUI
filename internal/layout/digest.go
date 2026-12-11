package layout

import (
	"encoding/binary"
	"hash/maphash"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

var measureSeed = maphash.MakeSeed()

func prepareMeasurement(n *widgets.Node) {
	n.Cache.ResetMeasurement()
	var live maphash.Hash
	if n.Cache.LayoutBound {
		live.SetSeed(measureSeed)
		live.WriteByte(1)
		writeDigestString(&live, n.Cache.LayoutText)
	}
	hasLiveText := n.Cache.LayoutBound
	for i, child := range n.Children {
		prepareMeasurement(child)
		if child.Cache.BoundTextDigest == 0 {
			continue
		}
		if !hasLiveText {
			live.SetSeed(measureSeed)
			live.WriteByte(0)
			hasLiveText = true
		}
		writeDigestWord(&live, uint64(i))
		writeDigestWord(&live, child.Cache.BoundTextDigest)
	}
	n.Cache.BoundTextDigest = 0
	if hasLiveText {
		n.Cache.BoundTextDigest = nonzeroDigest(&live)
	}
	if n.Cache.LayoutDigest == 0 {
		n.Cache.LayoutDigest = subtreeDigest(n)
	}
}

func subtreeDigest(n *widgets.Node) uint64 {
	var h maphash.Hash
	h.SetSeed(measureSeed)
	writeDigestString(&h, n.Type)
	if !writeDigestValue(&h, n.Props, 0) {
		return 0
	}
	writeDigestWord(&h, uint64(len(n.Children)))
	for _, child := range n.Children {
		if child.Cache.LayoutDigest == 0 {
			return 0
		}
		writeDigestWord(&h, child.Cache.LayoutDigest)
	}
	return nonzeroDigest(&h)
}

func nonzeroDigest(h *maphash.Hash) uint64 { return max(1, h.Sum64()) }

func writeDigestWord(h *maphash.Hash, word uint64) {
	var encoded [8]byte
	binary.LittleEndian.PutUint64(encoded[:], word)
	h.Write(encoded[:])
}

func writeDigestString(h *maphash.Hash, value string) {
	writeDigestWord(h, uint64(len(value)))
	h.WriteString(value)
}

func writeDigestValue(h *maphash.Hash, value any, depth int) bool {
	if depth > core.MaxValueDepth+1 {
		return false
	}
	switch v := value.(type) {
	case nil, string, bool, int, int64, float32, float64, core.BorderGlyphs, core.Sides, core.BorderSides,
		core.Rect, core.Theme, core.Style, core.UnderlineStyle, core.CursorStyle, core.Layer, core.EditorSpan:
		h.WriteByte(0)
		writeDigestWord(h, maphash.Comparable(measureSeed, value))
	case map[string]any:
		h.WriteByte(1)
		writeDigestWord(h, uint64(len(v)))
		var small [8]string
		keys := small[:0]
		for key := range v {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			writeDigestString(h, key)
			if !writeDigestValue(h, v[key], depth+1) {
				return false
			}
		}
	case []any:
		return writeDigestSlice(h, v, 2, depth)
	case []int:
		return writeDigestSlice(h, v, 3, depth)
	case []float64:
		return writeDigestSlice(h, v, 4, depth)
	case []string:
		return writeDigestSlice(h, v, 5, depth)
	case []core.EditorSpan:
		return writeDigestSlice(h, v, 6, depth)
	case core.StyledDocument:
		h.WriteByte(7)
		if _, _, blocks := v.SplitBlocks(); blocks {
			writeDigestWord(h, maphash.Comparable(measureSeed, v))
			return true
		}
		writeDigestString(h, v.PlainText())
	default:
		return false
	}
	return true
}

func writeDigestSlice[T any](h *maphash.Hash, values []T, tag byte, depth int) bool {
	h.WriteByte(tag)
	writeDigestWord(h, uint64(len(values)))
	for _, value := range values {
		if !writeDigestValue(h, value, depth+1) {
			return false
		}
	}
	return true
}
