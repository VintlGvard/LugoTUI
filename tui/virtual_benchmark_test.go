package tui_test

import (
	"strconv"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkVirtualList50000(b *testing.B) {
	for _, mode := range []string{"variable", "fixed"} {
		for _, path := range []string{"warm-frame", "pixel-scroll", "cold-jump"} {
			b.Run(mode+"/"+path, func(b *testing.B) {
				benchVirtualWindow(b, mode == "fixed", path)
			})
		}
	}
}

func benchVirtualWindow(b *testing.B, fixed bool, path string) {
	const count = 50_000
	calls := 0
	list := tui.VirtualList(count, func(i, width int) *tui.Node {
		if i < 0 || i >= count || width != 119 {
			b.Fatalf("render_item index=%d width=%d", i, width)
		}
		calls++
		label := tui.Text("строка " + strconv.Itoa(i) + " · 界 e\u0301 👩‍💻 status ok").Wrap(true)
		if fixed || i%3 == 0 {
			return label
		}
		detail := tui.Text("detail").Height(i % 3)
		return tui.Column(label, detail)
	}).SetID("items").Size(120, 40).EstimateHeight(2).Overscan(3).ShowScrollbar(true)
	if fixed {
		list.ItemHeight(1)
	}
	r, err := tui.LoadView(tui.Column(list))
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		b.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(120, 40)
	if err := r.ScrollToIndex("items", 25_000); err != nil {
		b.Fatal(err)
	}
	r.Draw(s, "")
	start := r.State("items").Scroll
	if calls < 2 || calls > 46 {
		b.Fatalf("unexpected materialization on cold frame: %d calls", calls)
	}
	calls = 0
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		switch path {
		case "pixel-scroll":
			if err := r.ScrollTo("items", start+i%2); err != nil {
				b.Fatal(err)
			}
		case "cold-jump":
			if err := r.ScrollToIndex("items", (i*113)%count); err != nil {
				b.Fatal(err)
			}
		}
		r.Draw(s, "")
		i++
	}
	if path == "warm-frame" && calls != 0 {
		b.Fatalf("warm frames rendered %d new items", calls)
	}
	b.ReportMetric(float64(calls)/float64(b.N), "render-calls/op")
}
