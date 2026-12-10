package tui_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func BenchmarkMemo(b *testing.B) {
	const sections = 10
	var ids [sections]string
	for i := range ids {
		ids[i] = "section:" + strconv.Itoa(i)
	}
	for _, leaves := range []int{1000, 4000} {
		for _, mode := range []string{"full", "memo"} {
			b.Run(fmt.Sprintf("%d/%s", leaves, mode), func(b *testing.B) {
				r, err := tui.LoadViewFunc(func(rt *tui.Runtime) *tui.Node {
					tick := strconv.Itoa(rt.Int("tick"))
					var children [sections]*tui.Node
					for i, id := range ids {
						label, key := "static", id
						if i == 0 {
							label, key = tick, id+":"+tick
						}
						build := func() *tui.Node {
							rows := make([]*tui.Node, leaves/sections)
							for row := range rows {
								rows[row] = tui.Text(label).Height(1)
							}
							return tui.Column(rows...).SetID(id)
						}
						if mode == "memo" {
							children[i] = rt.Memo(key, build)
						} else {
							children[i] = build()
						}
					}
					return tui.Column(children[:]...).SetID("root")
				})
				if err != nil {
					b.Fatal(err)
				}
				defer r.Close()
				b.ReportAllocs()
				b.ResetTimer()
				for i := 1; i <= b.N; i++ {
					if err := r.Set("tick", i); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
