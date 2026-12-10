package runtime

import (
	"fmt"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func BenchmarkScrollAnchorLayout(b *testing.B) {
	for _, anchored := range []bool{false, true} {
		b.Run(fmt.Sprintf("anchors=%t", anchored), func(b *testing.B) {
			rows := make([]*widgets.Node, 200)
			for i := range rows {
				rows[i] = widgets.Text("row text").SetID(fmt.Sprintf("row-%d", i)).Height(1)
			}
			root := widgets.Box(widgets.Scroll(rows...).SetID("sc").Height(20))
			if anchored {
				for i := range 12 {
					root.Add(widgets.Text("tooltip").AnchorTo(fmt.Sprintf("row-%d", i+1), "right"))
				}
			}
			r, err := LoadNode(root, nil, nil, false)
			if err != nil {
				b.Fatal(err)
			}
			defer r.Close()
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				if err := r.ScrollTo("sc", i%10); err != nil {
					b.Fatal(err)
				}
				if err := r.Layout(80, 24); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
