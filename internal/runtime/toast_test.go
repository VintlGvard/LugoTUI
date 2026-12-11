package runtime

import (
	"strconv"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestToastExpirationReturnsToIdle(t *testing.T) {
	r, err := LoadNode(widgets.Column(widgets.ToastHost(widgets.Toast("notice", "Work done").TTL(100))), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	clock := core.NewVirtualClock(time.Time{})
	r.clock = clock
	if err := r.Layout(48, 12); err != nil {
		t.Fatal(err)
	}
	if !r.NeedsTick() {
		t.Fatal("toast did not arm the ticker")
	}
	clock.Advance(100 * time.Millisecond)
	if err := r.Tick(clock.Now()); err != nil {
		t.Fatal(err)
	}
	if r.NeedsTick() {
		t.Fatal("expired toast still keeps the ticker running")
	}
	animation := r.AnimationRevision
	if err := r.Tick(clock.Now().Add(time.Minute)); err != nil || r.AnimationRevision != animation {
		t.Fatalf("expired toast produced another redraw: %v", err)
	}
	if err := r.Patch("notice", map[string]any{"ttl": 250}); err != nil {
		t.Fatal(err)
	}
	if err := r.Layout(48, 12); err != nil {
		t.Fatal(err)
	}
	if !r.NeedsTick() {
		t.Fatal("changed ttl did not restart the notification")
	}
}

func TestToastHostEnforcesStackAndLayer(t *testing.T) {
	toasts := make([]*widgets.Node, 9)
	for i := range toasts {
		toasts[i] = widgets.Toast(strconv.Itoa(i), "Notice")
	}
	r, err := LoadNode(widgets.ToastHost(toasts...), nil, nil, false)
	if err == nil {
		r.Close()
		t.Fatal("accepted an unbounded toast stack")
	}
	r, err = LoadNode(widgets.Column(widgets.ToastHost(toasts[:8]...).SetID("toasts")), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := r.Patch("toasts", map[string]any{"layer": string(core.LayerCritical)}); err == nil {
		t.Fatal("allowed a toast host on the critical layer")
	}
	if err := r.Replace("0", widgets.Button("Not a toast")); err == nil {
		t.Fatal("allowed a non-toast child via replacement")
	}
}

func BenchmarkToastIdle(b *testing.B) {
	r, err := LoadNode(widgets.Column(widgets.ToastHost(widgets.Toast("notice", "Work done").TTL(1))), nil, nil, false)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(r.Close)
	clock := core.NewVirtualClock(time.Time{})
	r.clock = clock
	if !r.NeedsTick() {
		b.Fatal("toast did not arm")
	}
	clock.Advance(time.Millisecond)
	if err := r.Tick(clock.Now()); err != nil {
		b.Fatal(err)
	}
	if err := r.Layout(48, 12); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if r.NeedsTick() {
			b.Fatal("expired toast is not idle")
		}
	}
}
