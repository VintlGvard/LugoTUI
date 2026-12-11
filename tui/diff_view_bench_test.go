package tui_test

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func BenchmarkDiffView5000(b *testing.B) {
	const hunk = "diff --git a/sample.go b/sample.go\n@@ -1,3332 +1,3332 @@ sample\n"
	const lines = " const limit = defaults.Limit\n-old := longRequest(retry, wait, limit, strategy)\n+new := longRequest(retry, wait2, limit, policy)\n"
	source := hunk + strings.Repeat(lines, 1666)
	b.Run("plain", func(b *testing.B) { benchmarkViewportDraw(b, tui.Viewport(source)) })
	for _, mode := range []string{"unified", "side_by_side"} {
		b.Run(mode, func(b *testing.B) { benchmarkViewportDraw(b, tui.DiffView(source).DiffMode(mode)) })
	}
}
