package tui_test

import (
	"testing"

	lugotui "github.com/VintlGvard/LugoTUI"
	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPublishedNodeCache(t *testing.T) {
	var published lugotui.Node
	published.Cache.LayoutText = "text"
	published.Cache.IntrinsicValid = true
	published.Cache.LinesCacheValid = true
	published.Cache.LinesCacheData = "old cache"
	published.Cache.ResetLineCache()
	n := tui.Node{Type: "text", Cache: published.Cache}
	if n.Cache.LayoutText != "text" || !n.Cache.IntrinsicValid || n.Cache.LinesCacheValid || n.Cache.LinesCacheData != nil {
		t.Fatalf("unexpected published cache state: %+v", n.Cache)
	}
}
