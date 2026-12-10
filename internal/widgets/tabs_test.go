package widgets

import (
	"strconv"
	"testing"
)

func BenchmarkTabsRetainedIdentity(b *testing.B) {
	panes := make([]*Node, 1024)
	for i := range panes {
		panes[i] = Tab(strconv.Itoa(i), "Панель 𠮷")
	}
	n := Tabs(panes...)
	TabIndex(n, "500")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if TabIndex(n, "500") != 500 {
			b.Fatal("pane identity changed")
		}
	}
}
