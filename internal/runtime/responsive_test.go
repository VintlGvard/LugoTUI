package runtime

import (
	"errors"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestResponsiveReadIsRolledBackWithTheView(t *testing.T) {
	renders := 0
	r, err := LoadViewFunc(func(r *Runtime) *widgets.Node {
		renders++
		if r.String("label") == "bad" {
			r.ViewportSize()
			return nil
		}
		return widgets.Text("static")
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Set("label", "bad"); err == nil {
		t.Fatal("expected Set to reject the nil view")
	}
	want := errors.New("cancel")
	if err := r.Batch(func() error {
		if err := r.Resize(99, 99); err == nil {
			t.Fatal("resize must not place shared geometry in a batch")
		}
		return want
	}); !errors.Is(err, want) {
		t.Fatalf("unexpected batch error: %v", err)
	}
	if err := r.Resize(80, 24); err != nil || renders != 2 {
		t.Fatalf("failed view subscribed to resize: renders=%d, err=%v", renders, err)
	}
}

func TestResponsiveRejectionKeepsTreeAndDoesNotRetryInLayout(t *testing.T) {
	renders := 0
	r, err := LoadViewFunc(func(r *Runtime) *widgets.Node {
		renders++
		w, _ := r.ViewportSize()
		if w == 10 {
			return nil
		}
		return widgets.Text("old")
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	root, rev := r.Root, r.Revision
	if err := r.Resize(10, 4); err == nil {
		t.Fatal("expected invalid responsive tree error")
	}
	if r.Root != root || r.Revision != rev || r.Root.Rect.W != 10 {
		t.Fatalf("resize must keep the old tree but place it at the new size: %+v", r.Root.Rect)
	}
	if err := r.Resize(10, 4); err != nil {
		t.Fatal(err)
	}
	if err := r.Layout(12, 4); err != nil {
		t.Fatal(err)
	}
	if w, h := r.ViewportSize(); renders != 2 || w != 12 || h != 4 {
		t.Fatalf("renders = %d, viewport = %dx%d", renders, w, h)
	}
	if err := r.Resize(14, 4); err != nil || renders != 3 || r.Revision != rev+1 {
		t.Fatalf("resize did not render after recovery: renders=%d, rev=%d, err=%v", renders, r.Revision, err)
	}
}

func TestResponsiveWithoutViewportReadDoesNotRender(t *testing.T) {
	renders := 0
	r, err := LoadViewFunc(func(*Runtime) *widgets.Node {
		renders++
		return widgets.Text("static")
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Resize(80, 24); err != nil {
		t.Fatal(err)
	}
	if renders != 1 || r.Root.Rect.W != 80 {
		t.Fatalf("non-responsive resize = %d renders, rect %+v", renders, r.Root.Rect)
	}
}
