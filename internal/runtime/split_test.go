package runtime

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestSplitCancelReleaseAndDeclaration(t *testing.T) {
	r, err := LoadNode(widgets.Split(widgets.Text("a").SetID("first"), widgets.Text("b")).SetID("split").SplitSize(12), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	requirePosition := func(want int) {
		t.Helper()
		if err := r.Layout(25, 5); err != nil {
			t.Fatal(err)
		}
		if got := r.Nodes["first"].Rect.W; got != want {
			t.Fatalf("divider at %d, want %d", got, want)
		}
	}
	mouse := func(x int, button tcell.ButtonMask) {
		t.Helper()
		if err := r.Mouse(tcell.NewEventMouse(x, 2, button, 0)); err != nil {
			t.Fatal(err)
		}
	}
	requirePosition(12)
	mouse(12, tcell.Button1)
	mouse(20, tcell.Button1)
	requirePosition(20)
	if err := r.Key(tcell.NewEventKey(tcell.KeyEscape, 0, 0)); err != nil {
		t.Fatal(err)
	}
	mouse(23, tcell.ButtonNone)
	requirePosition(12)
	mouse(12, tcell.Button1)
	mouse(18, tcell.Button1)
	r.SetWindowFocused(false)
	mouse(23, tcell.ButtonNone)
	r.SetWindowFocused(true)
	requirePosition(12)
	mouse(12, tcell.Button1)
	mouse(22, tcell.ButtonNone)
	requirePosition(22)
	if err := r.Patch("split", map[string]any{"min_size": 3}); err != nil {
		t.Fatal(err)
	}
	requirePosition(21)
	for _, size := range []int{5, 12} {
		if err := r.Patch("split", map[string]any{"split_size": size}); err != nil {
			t.Fatal(err)
		}
		requirePosition(size)
	}
	if err := r.Patch("split", map[string]any{"ratio": .5}); err == nil {
		t.Fatal("conflicting split modes accepted")
	}
	if err := r.Patch("split", map[string]any{"disabled": true}); err != nil {
		t.Fatal(err)
	}
	mouse(12, tcell.Button1)
	mouse(18, tcell.ButtonNone)
	requirePosition(12)
}

func BenchmarkSplitDividerMotion(b *testing.B) {
	r, err := LoadNode(widgets.Split(widgets.Text("first pane"), widgets.Text("second pane")).SetID("split"), nil, nil, false)
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(120, 40); err != nil {
		b.Fatal(err)
	}
	if err := r.Mouse(tcell.NewEventMouse(60, 20, tcell.Button1, 0)); err != nil {
		b.Fatal(err)
	}
	a := tcell.NewEventMouse(59, 20, tcell.Button1, 0)
	z := tcell.NewEventMouse(60, 20, tcell.Button1, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e := a
		if i%2 == 1 {
			e = z
		}
		if err := r.Mouse(e); err != nil {
			b.Fatal(err)
		}
	}
}
