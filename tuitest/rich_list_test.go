package tuitest

import (
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotRichListGroupsAndDisabledItems(t *testing.T) {
	items := []tui.ListItem{
		{ID: "one", Text: "Київ", Group: "Cities", Description: "capital", Detail: "界", Value: "choice-one"},
		{ID: "off", Text: "blocked", Group: "Other", Disabled: true},
		{ID: "two", Text: "élan", Group: "Cities", SearchTerms: []string{"другой"}, Boost: 8, Value: "choice-two"},
	}
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.RichList(items...).SetID("choices").OnSelect("pick"))},
		{"Lua", WithSource(`return {view = ui.list {id="choices", on_select="pick", items={
			{id="one", text="Київ", group="Cities", description="capital", detail="界", value="choice-one"},
			{id="off", text="blocked", group="Other", disabled=true},
			{id="two", text="élan", group="Cities", search_terms={"другой"}, boost=8, value="choice-two"},
		}}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			var picked atomic.Value
			p := New(t, WithSize(24, 12), WithClock(tui.NewVirtualClock(time.Time{})), tc.view,
				WithAction("pick", func(_ *tui.Runtime, event any) error {
					picked.Store(event.(map[string]any))
					calls.Add(1)
					return nil
				}))
			screen := p.Text()
			if strings.Count(screen, "Cities") != 1 || !strings.Contains(screen, "Київ") ||
				!strings.Contains(screen, "capital") || !strings.Contains(screen, "界") ||
				strings.Index(screen, "élan") < strings.Index(screen, "Київ") ||
				strings.Index(screen, "Other") < strings.Index(screen, "élan") {
				t.Fatalf("unexpected grouped layout: %q", screen)
			}
			p.ClickAt(0, 0)
			for y := 0; y < 12; y++ {
				if strings.Contains(p.Line(y), "blocked") {
					p.ClickAt(1, y)
					break
				}
			}
			if calls.Load() != 0 {
				t.Fatal("header or disabled row activated")
			}
			p.Press("End", "Enter")
			if calls.Load() != 1 {
				t.Fatalf("select calls = %d", calls.Load())
			}
			event := picked.Load().(map[string]any)
			if event["item_id"] != "two" || event["index"] != 3 || event["value"] != "choice-two" {
				t.Fatalf("selected event = %#v", event)
			}
			p.Resize(5, 12)
			if !strings.Contains(p.Text(), "élan") {
				t.Fatalf("narrow viewport lost a grapheme: %q", p.Text())
			}
		})
	}
}

func TestPilotRichListFilterStatusAndStaleResults(t *testing.T) {
	base := []tui.ListItem{
		{ID: "one", Text: "Київ", SearchTerms: []string{"Є"}},
		{ID: "two", Text: "élan", SearchTerms: []string{"Є"}, Boost: 20},
	}
	for _, tc := range []struct {
		name   string
		view   Option
		status func(*tui.Runtime, string) error
	}{
		{"Go", WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			status := rt.String("list_status")
			message := ""
			if status == "error" {
				message = "Try again"
			}
			return tui.Column(tui.List().SetID("choices").Source("items").Height(6).
				AlwaysFilter(true).Loading(status == "loading").ErrorText(message).EmptyText("No matches").OnHighlight("highlight").OnSelect("pick")).
				Key("F1", "reorder").Key("F2", "stale").Key("F3", "loading").Key("F4", "error").Key("F7", "ready").Key("F6", "results")
		}), func(rt *tui.Runtime, status string) error { return rt.Set("list_status", status) }},
		{"Lua", WithSource(`return {view=ui.column{
			keymap={F1="reorder",F2="stale",F3="loading",F4="error",F7="ready",F6="results"},
			ui.list{id="choices",height=6,source="items",always_filter=true,empty_text="No matches",on_highlight="highlight",on_select="pick"}
		}}`), func(rt *tui.Runtime, status string) error {
			message := ""
			if status == "error" {
				message = "Try again"
			}
			return rt.Patch("choices", map[string]any{"loading": status == "loading", "error_text": message})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var selectCount, highlightCount atomic.Int32
			var highlighted, selected atomic.Value
			p := New(t, WithSize(28, 7), WithClock(tui.NewVirtualClock(time.Time{})), tc.view, WithState("items", base),
				WithHandlers(map[string]tui.ActionHandler{
					"highlight": func(_ *tui.Runtime, event any) error {
						highlighted.Store(event.(map[string]any)["item_id"])
						highlightCount.Add(1)
						return nil
					},
					"pick": func(_ *tui.Runtime, event any) error {
						selected.Store(event.(map[string]any)["item_id"])
						selectCount.Add(1)
						return nil
					},
					"reorder": func(rt *tui.Runtime, _ any) error { return rt.Set("items", []tui.ListItem{base[1], base[0]}) },
					"stale":   func(rt *tui.Runtime, _ any) error { return rt.Set("items", base[:1]) },
					"loading": func(rt *tui.Runtime, _ any) error { return tc.status(rt, "loading") },
					"error":   func(rt *tui.Runtime, _ any) error { return tc.status(rt, "error") },
					"ready":   func(rt *tui.Runtime, _ any) error { return tc.status(rt, "") },
					"results": func(rt *tui.Runtime, _ any) error { return rt.Set("items", base) },
				}))
			p.Paste("є")
			if text := p.Text(); strings.Index(text, "élan") == -1 || strings.Index(text, "élan") > strings.Index(text, "Київ") {
				t.Fatalf("search terms and ranking: %q", text)
			}
			p.Press("Home")
			if highlighted.Load() != "two" || highlightCount.Load() != 1 {
				t.Fatalf("highlighted = %v (%d times)", highlighted.Load(), highlightCount.Load())
			}
			p.Press("F1", "Enter")
			p.Press("F2", "Enter")
			if selected.Load() != "two" || selectCount.Load() != 1 || highlightCount.Load() != 1 {
				t.Fatalf("replacement selected the wrong item: %v, %d selects, %d highlights", selected.Load(), selectCount.Load(), highlightCount.Load())
			}
			p.Press("F3", "Enter")
			p.AssertContains("Loading")
			p.Advance(time.Second)
			p.Press("F4", "Enter")
			p.AssertContains("Try again")
			p.Press("F7", "F6", "Enter")
			if selected.Load() != "two" || selectCount.Load() != 2 || highlightCount.Load() != 1 {
				t.Fatalf("restored selection = %v, %d selects, %d highlights; screen: %q", selected.Load(), selectCount.Load(), highlightCount.Load(), p.Text())
			}
			p.Type("zzz")
			p.AssertContains("No matches")
			p.Press("Enter")
			if selectCount.Load() != 2 {
				t.Fatal("empty results activated")
			}
		})
	}
}

func TestPilotRichListTypedHighlight(t *testing.T) {
	type highlight struct {
		index int
		value string
	}
	var events []highlight
	var mu sync.Mutex
	p := New(t, WithSize(16, 7), WithView(tui.RichList(
		tui.ListItem{ID: "first", Text: "первый", Value: "a"},
		tui.ListItem{ID: "second", Text: "второй", Value: "b"},
	).SetID("list").AlwaysFilter(true).OnHighlightItem(func(index int, value any) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, highlight{index, value.(string)})
	})))
	p.ClickAt(2, 2)
	p.ClickAt(2, 2)
	p.Type("перв")
	p.Press("Esc")
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(events, []highlight{{2, "b"}, {1, "a"}}) {
		t.Fatalf("mouse/filter highlights: %+v", events)
	}
}
