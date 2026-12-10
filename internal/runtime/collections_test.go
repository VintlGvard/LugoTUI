package runtime

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/gdamore/tcell/v2"
)

func TestCollectionValidation(t *testing.T) {
	cases := []struct {
		name string
		n    *widgets.Node
		bad  bool
	}{
		{"table", &widgets.Node{Type: "table", Props: map[string]any{"columns": []any{map[string]any{"title": "Name", "width": float64(8)}}, "rows": []any{[]any{"ok"}}}}, false},
		{"ragged", &widgets.Node{Type: "table", Props: map[string]any{"columns": []any{map[string]any{"title": "Name", "width": float64(8)}}, "rows": []any{[]any{"a", "b"}}}}, true},
		{"bad width", &widgets.Node{Type: "table", Props: map[string]any{"columns": []any{map[string]any{"title": "Name", "width": 1.5}}}}, true},
		{"unknown field", &widgets.Node{Type: "tree", Props: map[string]any{"items": []any{map[string]any{"id": "a", "text": "A", "oops": true}}}}, true},
		{"duplicate id", &widgets.Node{Type: "tree", Props: map[string]any{"items": []any{map[string]any{"id": "a", "text": "A", "children": []any{map[string]any{"id": "a", "text": "B"}}}}}}, true},
		{"highlight", &widgets.Node{Type: "viewport", Props: map[string]any{"highlights": []any{map[string]any{"start": float64(3), "end": float64(2)}}}}, true},
		{"limit", &widgets.Node{Type: "viewport", Props: map[string]any{"text": strings.Repeat("x", core.MaxText+1)}}, true},
		{"file path", &widgets.Node{Type: "filepicker", Props: map[string]any{"items": []any{map[string]any{"text": "file"}}}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := collections.Validate(tc.n); (err != nil) != tc.bad {
				t.Fatalf("error=%v bad=%v", err, tc.bad)
			}
		})
	}
}
func TestCollectionTreeFilterClone(t *testing.T) {
	r := &Runtime{State: map[string]*state.WidgetState{}, Data: map[string]any{}}
	tree := &widgets.Node{ID: "tree", Type: "tree", Props: map[string]any{"items": []any{map[string]any{"id": "a", "text": "A", "children": []any{map[string]any{"id": "b", "text": "B"}}}}}, Rect: core.Rect{W: 20, H: 8}}
	s, c := collections.State(r.widgetContext(), tree)
	if len(collections.Items(r.widgetContext(), tree, c)) != 1 {
		t.Fatal("collapsed tree")
	}
	if _, err := collections.HandleKey(r.widgetContext(), tree, tcell.NewEventKey(tcell.KeyRight, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if len(collections.Items(r.widgetContext(), tree, c)) != 2 {
		t.Fatal("expand")
	}
	collections.HandleKey(r.widgetContext(), tree, tcell.NewEventKey(tcell.KeyDown, 0, 0))
	collections.HandleKey(r.widgetContext(), tree, tcell.NewEventKey(tcell.KeyLeft, 0, 0))
	if s.Selected != 0 {
		t.Fatal("parent navigation")
	}
	collections.HandleKey(r.widgetContext(), tree, tcell.NewEventKey(tcell.KeyLeft, 0, 0))
	if len(collections.Items(r.widgetContext(), tree, c)) != 1 {
		t.Fatal("collapse")
	}
	clone := state.CloneCollectionState(c)
	clone.Expanded["a"] = true
	if c.Expanded["a"] {
		t.Fatal("clone aliases expansion")
	}
	list := &widgets.Node{ID: "list", Type: "list", Props: map[string]any{"filterable": true, "items": []any{"alphabet", map[string]any{"text": "ab", "description": "best"}, "zzz"}}, Rect: core.Rect{W: 20, H: 10}}
	_, lc := collections.State(r.widgetContext(), list)
	collections.HandleKey(r.widgetContext(), list, tcell.NewEventKey(tcell.KeyRune, '/', 0))
	collections.HandleKey(r.widgetContext(), list, tcell.NewEventKey(tcell.KeyRune, 'a', 0))
	collections.HandleKey(r.widgetContext(), list, tcell.NewEventKey(tcell.KeyRune, 'b', 0))
	collections.HandleKey(r.widgetContext(), list, tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	items := collections.Items(r.widgetContext(), list, lc)
	if len(items) != 2 || items[0].Text != "ab" || items[0].Index != 2 {
		t.Fatalf("fuzzy ranking: %+v", items)
	}
}
func TestCollectionPaintScrollAndMouse(t *testing.T) {
	r, err := Load(`local ui=require('ui'); return {view=ui.viewport{id='v',text='界a\nsecond\nthird',width=5,height=2,highlights={{start=1,['end']=1}}}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(5, 2)
	r.Draw(screen, "")
	ch, _, style, w := screen.GetContent(0, 0)
	_, _, attrs := style.Decompose()
	if ch != '界' || w != 2 || attrs&tcell.AttrReverse == 0 {
		t.Fatalf("grapheme/highlight %q %d %v", ch, w, attrs)
	}
	r.Key(tcell.NewEventKey(tcell.KeyEnd, 0, 0))
	r.Draw(screen, "")
	ch, _, _, _ = screen.GetContent(0, 0)
	if ch != 's' {
		t.Fatalf("end scroll %q", ch)
	}
	collections.HandleMouse(r.widgetContext(), r.Nodes["v"], tcell.NewEventMouse(1, 1, tcell.WheelUp, 0))
	if r.State["v"].Scroll != 0 {
		t.Fatal("wheel")
	}
	n := &widgets.Node{ID: "table", Type: "table", Props: map[string]any{"columns": []any{map[string]any{"title": "C", "width": float64(3)}}, "rows": []any{[]any{"界x"}, []any{"two"}}}, Rect: core.Rect{W: 5, H: 2}, Clip: core.Rect{W: 5, H: 2}}
	collections.Paint(r.widgetContext(), screen, n, tcell.StyleDefault, n.Rect, n.Clip)
	ch, _, _, _ = screen.GetContent(0, 0)
	if ch != 'C' {
		t.Fatal("table header")
	}
	collections.HandleKey(r.widgetContext(), n, tcell.NewEventKey(tcell.KeyDown, 0, 0))
	collections.Paint(r.widgetContext(), screen, n, tcell.StyleDefault, n.Rect, n.Clip)
	ch, _, _, _ = screen.GetContent(0, 1)
	if ch != 't' {
		t.Fatal("table selection scroll")
	}
}
func TestCollectionFileRestrictions(t *testing.T) {
	n := &widgets.Node{Type: "filepicker", Props: map[string]any{"allowed_extensions": []any{".go"}}}
	if !collections.FileAllowed(n, collections.Item{Path: "a.go"}) || collections.FileAllowed(n, collections.Item{Path: "a.txt"}) || collections.FileAllowed(n, collections.Item{Path: "dir", Dir: true}) {
		t.Fatal("file restrictions")
	}
	n.Props["dir_allowed"] = true
	if !collections.FileAllowed(n, collections.Item{Dir: true}) {
		t.Fatal("dir allowed")
	}
}

func TestViewportLineNumbersSoftWrapAndHorizontalClip(t *testing.T) {
	r, err := Load(`local ui = require('ui')
return {
  view = ui.column {
    id = 'root',
    ui.viewport { id = 'vp_wrap', width = 10, height = 3, soft_wrap = true, show_line_numbers = true, text = 'abcdefgh\nijklmnop\nend' },
    ui.viewport { id = 'vp_horiz', width = 10, height = 2, soft_wrap = false, show_line_numbers = true, text = '1234567890abcdef' }
  }
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(10, 5)
	r.Draw(screen, "")

	r0c1, _, _, _ := screen.GetContent(1, 0)
	r1c1, _, _, _ := screen.GetContent(1, 1)
	r2c1, _, _, _ := screen.GetContent(1, 2)
	if r0c1 != '1' || r1c1 != ' ' || r2c1 != '2' {
		t.Fatalf("expected logical line numbers [1, ' ', 2] on wrapped lines, got [%q, %q, %q]", r0c1, r1c1, r2c1)
	}

	if err := r.SetFocus("vp_wrap"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnd, 0, 0)); err != nil {
		t.Fatal(err)
	}
	r.Draw(screen, "")
	if r.State["vp_wrap"].Scroll != 2 {
		t.Fatalf("expected vp_wrap KeyEnd to reach scroll=2 (gutter-aware), got %d", r.State["vp_wrap"].Scroll)
	}

	if err := r.SetFocus("vp_horiz"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		if err := r.Key(tcell.NewEventKey(tcell.KeyRight, 0, 0)); err != nil {
			t.Fatal(err)
		}
	}
	r.Draw(screen, "")
	numCell, _, _, _ := screen.GetContent(1, 3)
	textCell, _, _, _ := screen.GetContent(3, 3)
	if numCell != '1' || textCell != '5' {
		t.Fatalf("expected line number '1' preserved and scrolled text '5' at x=3, got (%q, %q)", numCell, textCell)
	}
}

func TestFilepickerParentEntryBackspaceAndMouseDragGuard(t *testing.T) {
	r, err := Load(`local ui = require('ui')
return {
  view = ui.column {
    id = 'root',
    ui.filepicker {
      id = 'fp',
      height = 5,
      current_dir = '/a/b',
      items = {
        { text = '../', path = '..', is_dir = true },
        { text = '.env', path = '/a/b/.env', is_dir = false },
        { text = 'main.go', path = '/a/b/main.go', is_dir = false }
      },
      on_navigate = 'nav',
      on_select = 'sel'
    },
    ui.tree {
      id = 'tr',
      height = 4,
      items = { { id = 'n1', text = 'root', children = { { id = 'n2', text = 'leaf' } } } },
      on_select = 'sel'
    }
  },
  actions = {
    nav = function(e) host.dispatch('nav', e) end,
    sel = function(e) host.dispatch('sel', e) end
  }
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	_, fpCol := collections.State(r.widgetContext(), r.Nodes["fp"])
	fpItems := collections.Items(r.widgetContext(), r.Nodes["fp"], fpCol)
	if len(fpItems) != 2 || fpItems[0].Path != ".." {
		t.Fatalf("expected '..' visible and '.env' hidden, got %+v", fpItems)
	}

	if err := r.SetFocus("fp"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyBackspace2, 0, 0)); err != nil {
		t.Fatal(err)
	}
	ev := r.DrainEvents()
	if len(ev) != 1 || ev[0].Action != "nav" || ev[0].Payload.(map[string]any)["path"] != "/a" {
		t.Fatalf("expected backspace navigation to /a, got %+v", ev)
	}

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(30, 12)
	r.Draw(screen, "")

	trY := r.Nodes["tr"].Rect.Y
	if err := r.Mouse(tcell.NewEventMouse(0, trY, tcell.Button1, 0)); err != nil {
		t.Fatal(err)
	}
	if err := r.Mouse(tcell.NewEventMouse(10, trY, tcell.Button1, 0)); err != nil {
		t.Fatal(err)
	}
	if err := r.Mouse(tcell.NewEventMouse(10, trY, tcell.ButtonNone, 0)); err != nil {
		t.Fatal(err)
	}
	if selEv := r.DrainEvents(); len(selEv) != 0 {
		t.Fatalf("expected tree toggle without drag activation, got %+v", selEv)
	}
}

func TestCollectionValidationAndTableTitleWidth(t *testing.T) {
	tbl := widgets.Table([]widgets.TableColumn{{Title: "Привет"}}, [][]string{{"ok"}})
	cols := tbl.Props["columns"].([]any)
	if w := cols[0].(map[string]any)["width"].(int); w != 8 {
		t.Fatalf("expected display width 8 for 'Привет', got %d", w)
	}

	badProps := &widgets.Node{Type: "text", ID: "t", Props: map[string]any{"columns": []any{}}}
	if collections.Validate(badProps) == nil {
		t.Fatal("expected collection property on text node to fail")
	}

	badCell := &widgets.Node{Type: "table", ID: "tbl", Props: map[string]any{
		"columns": []any{map[string]any{"title": "A", "width": float64(5)}},
		"rows":    []any{[]any{map[string]any{"text": "x", "bold": "nope"}}},
	}}
	if collections.Validate(badCell) == nil {
		t.Fatal("expected non-boolean table cell bold to fail")
	}
}

func TestScrollDigestDeterministicAndCollectionCacheInvalidates(t *testing.T) {
	r, err := Load(`return {
		view = ui.column{
			id = "root",
			ui.scroll{ id = "s1", ui.text{ text = "a" } },
			ui.scroll{ id = "s2", ui.text{ text = "b" } },
			ui.list{ id = "lst", filterable = true, items = { "alpha", "beta", "gamma" } },
		},
	}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	r.State["s1"].Scroll = 1
	r.State["s2"].Scroll = 3
	first := r.scrollDigest()
	for i := 0; i < 32; i++ {
		if got := r.scrollDigest(); got != first {
			t.Fatalf("non-deterministic scrollDigest on iter %d: %d != %d", i, got, first)
		}
	}

	lst := r.Nodes["lst"]
	_, c := collections.State(r.widgetContext(), lst)
	items1 := collections.Items(r.widgetContext(), lst, c)
	items2 := collections.Items(r.widgetContext(), lst, c)
	if len(items1) != 3 || &items1[0] != &items2[0] {
		t.Fatal("expected collections.Items cache hit")
	}
	c.Query = "be"
	items3 := collections.Items(r.widgetContext(), lst, c)
	if len(items3) != 1 || items3[0].Text != "beta" {
		t.Fatalf("expected cache invalidation on query change, got %+v", items3)
	}
}

func BenchmarkCollectionItemsCached(b *testing.B) {
	items := make([]string, 500)
	for i := range items {
		items[i] = "item"
	}
	r, err := LoadNode(widgets.List(items...).SetID("lst").Prop("filterable", true), nil, nil, false)
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	n := r.Nodes["lst"]
	ctx := r.visualContext()
	_, c := collections.State(&ctx, n)
	c.Query = "it"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := r.visualContext()
		_ = collections.Items(&ctx, n, c)
	}
}

func BenchmarkViewportCachedLines(b *testing.B) {
	n := widgets.Viewport("").SoftWrap(true)
	n.Cache.LastPropText = strings.Repeat("hello world line\n", 200)
	s := &state.WidgetState{}
	widgets.PrepareViewport(n, s, 40, 24)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = widgets.PrepareViewport(n, s, 40, 24)
	}
}

func TestViewportCRLFMatchesLF(t *testing.T) {
	renderViewport := func(txt string, h int, scrollEnd bool, hl ...widgets.HighlightSpan) ([]string, bool) {
		t.Helper()
		r, err := LoadNode(widgets.Column(
			widgets.Viewport(txt, hl...).SetID("vp").Prop("show_line_numbers", true).Prop("soft_wrap", true).Size(30, h),
		).SetID("root"), nil, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		s := tcell.NewSimulationScreen("UTF-8")
		if err := s.Init(); err != nil {
			t.Fatal(err)
		}
		defer s.Fini()
		s.SetSize(30, h)
		if scrollEnd {
			if err := r.SetFocus("vp"); err != nil {
				t.Fatal(err)
			}
			r.Draw(s, "")
			if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'G', 0)); err != nil {
				t.Fatal(err)
			}
		}
		r.Draw(s, "")
		rows := make([]string, h)
		hasReverse := false
		for y := 0; y < h; y++ {
			var b strings.Builder
			for x := 0; x < 30; x++ {
				ch, _, st, _ := s.GetContent(x, y)
				_, _, attrs := st.Decompose()
				if attrs&tcell.AttrReverse != 0 {
					hasReverse = true
				}
				b.WriteRune(ch)
			}
			rows[y] = strings.TrimRight(b.String(), " ")
		}
		return rows, hasReverse
	}

	lf, _ := renderViewport("alpha\nbeta\ngamma", 5, false)
	crlf, _ := renderViewport("alpha\r\nbeta\r\ngamma", 5, false)
	if strings.Join(lf, "|") != strings.Join(crlf, "|") {
		t.Fatalf("CRLF render mismatch:\nLF:   %q\nCRLF: %q", lf, crlf)
	}

	lfEnd, _ := renderViewport("alpha\nbeta\ngamma", 2, true)
	crlfEnd, _ := renderViewport("alpha\r\nbeta\r\ngamma", 2, true)
	if strings.Join(lfEnd, "|") != strings.Join(crlfEnd, "|") {
		t.Fatalf("CRLF scrolled render mismatch:\nLF:   %q\nCRLF: %q", lfEnd, crlfEnd)
	}

	crlfHL, rev := renderViewport("alpha\r\nbeta\r\ngamma", 5, false, widgets.HighlightSpan{Start: 7, End: 10})
	if !rev || len(crlfHL) == 0 {
		t.Fatalf("expected highlight reverse attribute on CRLF viewport, got rev=%v rows=%q", rev, crlfHL)
	}
}

func TestCollectionMouseIgnoresClicksBeyondRenderedPage(t *testing.T) {
	items := make([]string, 10)
	for i := range items {
		items[i] = string(rune('A' + i))
	}
	var chgCalls, selCalls int
	r, err := LoadNode(widgets.Column(
		widgets.List(items...).SetID("lst").
			Prop("filterable", true).
			Prop("page_size", 2).
			Prop("show_title", false).
			Prop("show_status", false).
			Prop("show_help", false).
			Prop("show_pagination", false).
			OnChange("chg").
			OnSelect("sel").
			Size(20, 8),
	).SetID("root"), nil, map[string]GoActionFunc{
		"chg": func(*Runtime, map[string]any) error { chgCalls++; return nil },
		"sel": func(*Runtime, map[string]any) error { selCalls++; return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(20, 8)
	r.Draw(s, "")

	click := func(x, y int) {
		t.Helper()
		if err := r.Mouse(tcell.NewEventMouse(x, y, tcell.Button1, 0)); err != nil {
			t.Fatal(err)
		}
		if err := r.Mouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0)); err != nil {
			t.Fatal(err)
		}
	}

	click(1, 2)
	if r.State["lst"].Selected != 1 || chgCalls != 1 || selCalls != 1 {
		t.Fatalf("click on 2nd rendered row failed: selected=%d chg=%d sel=%d", r.State["lst"].Selected, chgCalls, selCalls)
	}

	chgCalls, selCalls = 0, 0
	click(1, 3)
	if r.State["lst"].Selected != 1 || chgCalls != 0 || selCalls != 0 {
		t.Fatalf("click below rendered page selected hidden row: selected=%d chg=%d sel=%d", r.State["lst"].Selected, chgCalls, selCalls)
	}

	r.State["lst"].Scroll = 3
	r.State["lst"].Selected = 3
	r.Draw(s, "")
	chgCalls, selCalls = 0, 0
	click(1, 3)
	if r.State["lst"].Selected != 3 || chgCalls != 0 || selCalls != 0 {
		t.Fatalf("scrolled click below rendered page selected hidden row: selected=%d chg=%d sel=%d", r.State["lst"].Selected, chgCalls, selCalls)
	}

	r2, err := LoadNode(widgets.Column(
		widgets.List().SetID("desc_lst").
			Prop("filterable", true).
			Prop("show_title", false).
			Prop("show_status", false).
			Prop("show_help", false).
			Prop("show_pagination", false).
			Prop("items", []any{
				map[string]any{"text": "one", "description": "d1"},
				map[string]any{"text": "two", "description": "d2"},
				map[string]any{"text": "three", "description": "d3"},
			}).
			OnChange("chg").
			OnSelect("sel").
			Size(20, 4),
	).SetID("root"), nil, map[string]GoActionFunc{
		"chg": func(*Runtime, map[string]any) error { chgCalls++; return nil },
		"sel": func(*Runtime, map[string]any) error { selCalls++; return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	s.SetSize(20, 4)
	r2.Draw(s, "")

	chgCalls, selCalls = 0, 0
	if err := r2.Mouse(tcell.NewEventMouse(1, 2, tcell.Button1, 0)); err != nil {
		t.Fatal(err)
	}
	_ = r2.Mouse(tcell.NewEventMouse(1, 2, tcell.ButtonNone, 0))
	if r2.State["desc_lst"].Selected != 0 || selCalls != 1 {
		t.Fatalf("click on visible description row failed: selected=%d sel=%d", r2.State["desc_lst"].Selected, selCalls)
	}

	chgCalls, selCalls = 0, 0
	if err := r2.Mouse(tcell.NewEventMouse(1, 3, tcell.Button1, 0)); err != nil {
		t.Fatal(err)
	}
	_ = r2.Mouse(tcell.NewEventMouse(1, 3, tcell.ButtonNone, 0))
	if r2.State["desc_lst"].Selected != 0 || chgCalls != 0 || selCalls != 0 {
		t.Fatalf("click on unrendered trailing stride row selected item: selected=%d chg=%d sel=%d", r2.State["desc_lst"].Selected, chgCalls, selCalls)
	}
}
