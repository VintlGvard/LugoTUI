package virtual

import (
	"math/bits"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type heightIndex struct {
	count, estimate, extent int
	heights, sums           []int32
}

func newHeightIndex(count, estimate int, fixed bool) heightIndex {
	h := heightIndex{count: count, estimate: estimate, extent: count * estimate}
	if !fixed && count > 0 {
		h.heights = make([]int32, count)
		h.sums = make([]int32, count+1)
	}
	return h
}

func (h *heightIndex) height(i int) int {
	if h.heights != nil && h.heights[i] != 0 {
		return int(h.heights[i])
	}
	return h.estimate
}

func (h *heightIndex) set(i, height int) bool {
	if h.heights == nil || i < 0 || i >= h.count || height < 1 || height > core.MaxVirtualItemHeight {
		return false
	}
	delta := height - h.height(i)
	h.heights[i] = int32(height)
	if delta == 0 {
		return false
	}
	h.extent += delta
	for k := i + 1; k <= h.count; k += k & -k {
		h.sums[k] += int32(delta)
	}
	return true
}

func (h *heightIndex) rebuild() {
	clear(h.sums)
	h.extent = h.count * h.estimate
	for i, height := range h.heights {
		k := i + 1
		if height != 0 {
			delta := height - int32(h.estimate)
			h.sums[k] += delta
			h.extent += int(delta)
		}
		if parent := k + (k & -k); parent <= h.count {
			h.sums[parent] += h.sums[k]
		}
	}
}

func (h *heightIndex) total() int { return h.extent }

func (h *heightIndex) prefix(end int) int {
	end = min(h.count, max(0, end))
	p := end * h.estimate
	if h.sums != nil {
		for k := end; k > 0; k -= k & -k {
			p += int(h.sums[k])
		}
	}
	return p
}

func (h *heightIndex) locate(offset int) (int, int) {
	if h.count == 0 {
		return -1, 0
	}
	offset = min(h.extent-1, max(0, offset))
	if h.sums == nil {
		row := offset / h.estimate
		return row, row * h.estimate
	}
	row, start := 0, 0
	for step := 1 << (bits.Len(uint(h.count)) - 1); step > 0; step >>= 1 {
		k := row + step
		if k <= h.count {
			end := start + (k&-k)*h.estimate + int(h.sums[k])
			if end <= offset {
				row, start = k, end
			}
		}
	}
	return row, start
}
