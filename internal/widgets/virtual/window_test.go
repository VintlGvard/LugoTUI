package virtual

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestVirtualWindowIsBoundedAndReusesRows(t *testing.T) {
	n := widgets.VirtualList(50_000).Overscan(2)
	n.Rect = core.Rect{W: 20, H: 10}
	n.Clip = n.Rect
	s := &state.WidgetState{}
	calls := 0
	render := func(i, width int, _ any) (*widgets.Node, error) {
		if i < 0 || i >= 50_000 || width != 20 {
			t.Fatalf("bad render_item arguments: %d/%d", i, width)
		}
		calls++
		return widgets.NewNode("text").Text("row").Height(1 + i%4), nil
	}
	prepare := func() {
		t.Helper()
		used, err := Prepare(n, s, nil, render, Budget{Nodes: 30, Bytes: 200})
		if err != nil || used.Nodes > n.Rect.H+4 || len(cached(s).entries) != used.Nodes {
			t.Fatalf("unbounded prepare: %+v/%v, cache=%d", used, err, len(cached(s).entries))
		}
	}
	prepare()
	firstWindowCalls := calls
	for range 100 {
		prepare()
	}
	if calls != firstWindowCalls || calls > 14 {
		t.Fatalf("warm prepare used renderer: initial=%d total=%d", firstWindowCalls, calls)
	}
	s.ScrollBox.Pending = &state.ScrollIntent{ItemIndex: 40_001}
	prepare()
	if top := VisibleFrame(s).Rows[0].Index; top != 40_000 || cached(s).entries[0] != nil {
		t.Fatalf("jump top=%d; old offscreen row retained=%v", top, cached(s).entries[0] != nil)
	}
	if calls > firstWindowCalls+14 {
		t.Fatalf("jump materialized nonvisible path: %d render calls", calls-firstWindowCalls)
	}
	s.ScrollBox.Pending = &state.ScrollIntent{Bottom: true}
	prepare()
	last := VisibleFrame(s).Rows[len(VisibleFrame(s).Rows)-1]
	if last.Index != 49_999 || !s.ScrollBox.Following || s.Scroll != s.ScrollBox.MaxY {
		t.Fatalf("tail=%d scroll=%d/%d", last.Index, s.Scroll, s.ScrollBox.MaxY)
	}
}

func TestVirtualWindowRecoversWhenBudgetBecomesAvailable(t *testing.T) {
	n := widgets.VirtualList(4).ItemHeight(1)
	n.Rect = core.Rect{W: 10, H: 4}
	n.Clip = n.Rect
	s := &state.WidgetState{}
	if _, err := Prepare(n, s, nil, nil, Budget{Nodes: 1, Bytes: 100}); err != errWindowBudget {
		t.Fatalf("exhausted window error = %v", err)
	}
	if _, err := Prepare(n, s, nil, nil, Budget{Nodes: 4, Bytes: 100}); err != nil {
		t.Fatal(err)
	}
	if got := len(VisibleFrame(s).Rows); got != 4 {
		t.Fatalf("recovered window has %d rows, want 4", got)
	}
}

func TestVirtualStream50000KeepsTailAndReadingAnchor(t *testing.T) {
	const count = 50_000
	rows := make([]any, count)
	labels := [...]string{"row", "row\ndetail", "строка 界 e\u0301 👩‍💻 continued"}
	for i := range rows {
		rows[i] = labels[i%len(labels)]
	}
	rows[count-16] = map[string]any{"id": "reading", "text": "reading\nmore"}
	n := widgets.VirtualList(0).Source("rows").StickyBottom(true).EstimateHeight(2).Overscan(3)
	n.Rect = core.Rect{W: 20, H: 6}
	n.Clip = n.Rect
	s := &state.WidgetState{}
	prepare := func() *projection {
		t.Helper()
		used, err := Prepare(n, s, map[string]any{"rows": rows}, nil, Budget{Nodes: 24, Bytes: 8_000})
		if err != nil || used.Nodes > n.Rect.H+6 {
			t.Fatalf("stream window = %+v, err=%v", used, err)
		}
		return cached(s)
	}
	for range 4 {
		p := prepare()
		if last := p.frame.Rows[len(p.frame.Rows)-1].Index; last != len(rows)-1 || !s.ScrollBox.Following {
			t.Fatalf("tail rendered %d while appending to %d rows", last, len(rows))
		}
		rows = append(append(make([]any, 0, len(rows)+1), rows...), "new tail\ncontinued")
	}
	s.ScrollBox.Pending = &state.ScrollIntent{ItemIndex: count - 15}
	if p := prepare(); p.top.id != "reading" || s.ScrollBox.Following {
		t.Fatalf("did not leave tail at reading anchor: %+v", p.top)
	}
	for _, width := range []int{22, 11, 26} {
		rows = append([]any{"prepended and taller\nmore\nmore"}, rows...)
		n.Rect.W, n.Clip.W = width, width
		p := prepare()
		if p.top.id != "reading" || p.top.cell != 0 || s.ScrollBox.Following {
			t.Fatalf("width=%d moved reading anchor: %+v", width, p.top)
		}
	}
}

func TestVirtualOversizedKeepsIntraRowAnchor(t *testing.T) {
	rows := []any{
		map[string]any{"id": "a", "text": "first"},
		map[string]any{"id": "b", "text": strings.Repeat("large\n", 99) + "large"},
		map[string]any{"id": "c", "text": "last"},
	}
	n := widgets.VirtualList(0).Source("rows").Overscan(1)
	n.Rect = core.Rect{W: 15, H: 5}
	n.Clip = n.Rect
	s := &state.WidgetState{}
	prepare := func() Row {
		t.Helper()
		_, err := Prepare(n, s, map[string]any{"rows": rows}, nil, Budget{Nodes: 20, Bytes: 10_000})
		if err != nil {
			t.Fatal(err)
		}
		v := VisibleFrame(s)
		if len(v.Rows) != 1 {
			t.Fatalf("oversized window = %+v", v.Rows)
		}
		return v.Rows[0]
	}
	_, err := Prepare(n, s, map[string]any{"rows": rows}, nil, Budget{Nodes: 20, Bytes: 10_000})
	if err != nil {
		t.Fatal(err)
	}
	layout.MoveScroll(s, 0, 20)
	r := prepare()
	if r.Index != 1 || r.Node.Rect.Y != -19 || r.Node.Clip != n.Rect {
		t.Fatalf("initial oversized row: index=%d rect=%+v clip=%+v", r.Index, r.Node.Rect, r.Node.Clip)
	}
	rows = append([]any{map[string]any{"id": "new", "text": "new\ntwo"}}, rows...)
	n.Rect.W, n.Clip.W = 12, 12
	r = prepare()
	if r.Index != 2 || r.Node.Rect.Y != -19 || r.Node.Clip != n.Rect {
		t.Fatalf("anchor moved after reset / resize: index=%d rect=%+v clip=%+v", r.Index, r.Node.Rect, r.Node.Clip)
	}
}

func TestVirtualAutoRailSettlesForWidthSensitiveRenderer(t *testing.T) {
	n := widgets.VirtualList(1).Prop("show_scrollbar", "auto")
	n.Rect = core.Rect{W: 16, H: 2}
	n.Clip = n.Rect
	s := &state.WidgetState{}
	calls := 0
	render := func(_, width int, _ any) (*widgets.Node, error) {
		calls++
		h := 1
		if width == 16 {
			h = 4
		}
		return widgets.NewNode("text").Text("row").Height(h), nil
	}
	for range 5 {
		if _, err := Prepare(n, s, nil, render, Budget{Nodes: 4, Bytes: 100}); err != nil {
			t.Fatal(err)
		}
		if !n.Cache.Scrollbar {
			t.Fatal("auto rail disappeared without an input change")
		}
	}
	if calls != 2 {
		t.Fatalf("auto rail rebuilt the same window: %d calls", calls)
	}
}
