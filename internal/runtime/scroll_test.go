package runtime

import (
	"errors"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestScrollIntentsUseCommittedExtentAndRollBack(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		rows := make([]*widgets.Node, rt.Int("rows", 3))
		for i := range rows {
			rows[i] = widgets.Text("row").Height(1)
		}
		return widgets.Box(widgets.Scroll(rows...).SetID("s").Height(2))
	}, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	layout := func() {
		t.Helper()
		if err := r.Layout(12, 4); err != nil {
			t.Fatal(err)
		}
	}
	layout()
	if err := r.Batch(func() error {
		if err := r.Set("rows", 8); err != nil {
			return err
		}
		return r.ScrollToBottom("s")
	}); err != nil {
		t.Fatal(err)
	}
	layout()
	if !r.IsAtBottom("s") || r.State["s"].Scroll != 6 {
		t.Fatalf("intent used stale extent: offset=%d", r.State["s"].Scroll)
	}
	abort := errors.New("abort")
	checkRollback := func(name string, body func() error, want error) {
		t.Helper()
		rev := r.Revision
		if err := r.Batch(body); err == nil || want != nil && !errors.Is(err, want) {
			t.Fatalf("%s: expected batch rejection, got %v", name, err)
		}
		layout()
		if !r.IsAtBottom("s") || r.Revision != rev || r.State["s"].Scroll != 6 || r.Int("rows") != 8 {
			t.Fatalf("%s leaked intent, data or revision: offset=%d rows=%d rev=%d", name, r.State["s"].Scroll, r.Int("rows"), r.Revision)
		}
	}
	checkRollback("handler error", func() error {
		if err := r.ScrollTo("s", 0); err != nil {
			return err
		}
		return abort
	}, abort)
	checkRollback("invalid final target", func() error {
		if err := r.Set("rows", 12); err != nil {
			return err
		}
		if err := r.ScrollTo("s", 0); err != nil {
			return err
		}
		return r.ScrollTo("missing", 0)
	}, nil)
}

func TestScrollExtent(t *testing.T) {
	for _, tc := range []struct {
		name, children string
		want           int
	}{
		{"fits", `ui.text{text='one',height=1,shrink=0}`, 0},
		{"overflows", `ui.text{text='one',height=15,shrink=0}`, 5},
		{"gap and margins", `ui.text{text='one',height=6,margin=1,shrink=0},ui.text{text='two',height=6,margin=1,shrink=0}`, 8},
		{"min height overrides basis", `ui.text{text='one',height=1,min_height=15,shrink=0}`, 5},
		{"hidden", `ui.text{text='one',height=1,shrink=0},ui.text{text='hidden',height=100,hidden=true}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Load(`return {view=ui.scroll{id='scroll',gap=2,` + tc.children + `}}`)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(30, 10)
			r.State["scroll"].Scroll = 100
			r.Draw(screen, "")
			if got := r.State["scroll"].Scroll; got != tc.want {
				t.Fatalf("scroll=%d, want %d", got, tc.want)
			}
		})
	}
}
