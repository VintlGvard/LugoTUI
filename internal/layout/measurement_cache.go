package layout

import (
	"container/list"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

const (
	measureMaxEntries = 4096
	measureMaxBytes   = 512 * 1024
	measureEntryBytes = 160
	intrinsicWidth    = -1
)

type measureKey struct {
	shape, boundText uint64
	width            int
}

type measuredSize struct{ width, height float64 }

type measureEntry struct {
	key  measureKey
	size measuredSize
}

type MeasureStats struct {
	Hits, Misses, Evictions uint64
	Entries, Bytes          int
}

type MeasureCache struct {
	recent list.List
	byKey  map[measureKey]*list.Element
	limit  int
	stats  MeasureStats
}

func NewMeasureCache() *MeasureCache {
	return newMeasureCache(measureMaxEntries, measureMaxBytes)
}

func newMeasureCache(maxEntries, maxBytes int) *MeasureCache {
	return &MeasureCache{limit: min(maxEntries, maxBytes/measureEntryBytes)}
}

func (c *MeasureCache) Stats() MeasureStats {
	stats := c.stats
	stats.Entries = len(c.byKey)
	stats.Bytes = stats.Entries * measureEntryBytes
	return stats
}

func (c *MeasureCache) load(key measureKey) (measuredSize, bool) {
	if entry := c.byKey[key]; entry != nil {
		c.stats.Hits++
		c.recent.MoveToFront(entry)
		return entry.Value.(*measureEntry).size, true
	}
	c.stats.Misses++
	return measuredSize{}, false
}

func (c *MeasureCache) store(key measureKey, size measuredSize) {
	if c.limit <= 0 {
		return
	}
	if existing := c.byKey[key]; existing != nil {
		existing.Value.(*measureEntry).size = size
		c.recent.MoveToFront(existing)
		return
	}
	if len(c.byKey) == c.limit {
		oldest := c.recent.Back()
		entry := oldest.Value.(*measureEntry)
		delete(c.byKey, entry.key)
		*entry = measureEntry{key, size}
		c.recent.MoveToFront(oldest)
		c.byKey[key] = oldest
		c.stats.Evictions++
		return
	}
	if c.byKey == nil {
		c.byKey = make(map[measureKey]*list.Element)
	}
	c.byKey[key] = c.recent.PushFront(&measureEntry{key, size})
}

type measurePass struct {
	cache   *MeasureCache
	editors map[string]*state.WidgetState
}

func (m measurePass) key(n *widgets.Node, width int) (measureKey, bool) {
	return measureKey{n.Cache.LayoutDigest, n.Cache.BoundTextDigest, width}, m.cache != nil && n.Cache.LayoutDigest != 0
}

func PlaceFrame(root *widgets.Node, states map[string]*state.WidgetState, w, h int, hasAnchors bool, cache *MeasureCache) error {
	pass := measurePass{cache: cache, editors: states}
	pass.layout(root, w, h)
	ApplyScroll(root, states)
	if hasAnchors {
		return pass.resolveAnchors(root, states, core.Rect{W: w, H: h})
	}
	return nil
}
