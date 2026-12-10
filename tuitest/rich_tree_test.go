package tuitest

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotTreeLazyExpansionAndSourceIdentity(t *testing.T) {
	logs := tui.TreeItemSpec{ID: "logs", Text: "Logs", Icon: "📁", Lazy: true}
	files := tui.TreeItemSpec{ID: "files", Text: "Местные", Children: []tui.TreeItemSpec{{ID: "uk", Text: "Київ é", Icon: "界"}}}
	loaded := logs
	loaded.Children = []tui.TreeItemSpec{{ID: "log", Text: "Ready", Expanded: true}}
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.Column(tui.RichTree().SetID("tree").Height(7).Source("nodes").Filterable(true).
			OnExpand("expand").OnSelect("pick").EmptyText("No branches")).
			Key("F1", "load").Key("F2", "partial").Key("F3", "restore").Key("F4", "empty"))},
		{"Lua", WithSource(`return {view=ui.column{keymap={F1="load",F2="partial",F3="restore",F4="empty"},
			ui.tree{id="tree",height=7,source="nodes",filterable=true,on_expand="expand",on_select="pick",empty_text="No branches"}
		}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var expanded, picked []string
			var mu sync.Mutex
			collect := func(events *[]string) tui.ActionHandler {
				return func(_ *tui.Runtime, event any) error {
					mu.Lock()
					defer mu.Unlock()
					value := event.(map[string]any)
					id, _ := value["item_id"].(string)
					*events = append(*events, id)
					return nil
				}
			}
			p := New(t, WithSize(28, 7), WithClock(tui.NewVirtualClock(time.Time{})), tc.view,
				WithState("nodes", []tui.TreeItemSpec{logs, files}), WithHandlers(map[string]tui.ActionHandler{
					"expand": collect(&expanded), "pick": collect(&picked),
					"load":    func(rt *tui.Runtime, _ any) error { return rt.Set("nodes", []tui.TreeItemSpec{files, loaded}) },
					"partial": func(rt *tui.Runtime, _ any) error { return rt.Set("nodes", []tui.TreeItemSpec{files}) },
					"restore": func(rt *tui.Runtime, _ any) error { return rt.Set("nodes", []tui.TreeItemSpec{loaded, files}) },
					"empty":   func(rt *tui.Runtime, _ any) error { return rt.Set("nodes", []tui.TreeItemSpec{}) },
				}))
			p.AssertContains("📁 Logs")
			p.Press("Right", "Right")
			p.Advance(time.Second)
			p.Resize(24, 7)
			p.Press("Enter", "F1", "Right", "Enter", "F2", "Enter", "F3", "Enter")
			p.AssertContains("Ready")
			p.Press("Left", "Left")
			if strings.Contains(p.Text(), "Ready") {
				t.Fatalf("branch did not collapse: %q", p.Text())
			}
			p.Press("/")
			p.Paste("КИЇВ")
			p.Press("Enter")
			p.AssertContains("Местные")
			icon, _ := p.Cell(4, 2)
			label, _ := p.Cell(7, 2)
			if icon.Rune != '界' || icon.Width != 2 || label.Rune != 'К' || !strings.Contains(p.Line(2), "Київ é") {
				t.Fatalf("Unicode icon or label geometry: %q", p.Text())
			}
			if strings.Contains(p.Text(), "Logs") {
				t.Fatalf("unmatched branch survived filtering: %q", p.Text())
			}
			p.Press("Esc", "Enter")
			if strings.Contains(p.Text(), "Київ") || strings.Contains(p.Text(), "Ready") {
				t.Fatalf("filter changed retained expansion: %q", p.Text())
			}
			p.Press("Right")
			p.AssertContains("Ready")
			p.Press("F4", "Enter")
			p.AssertContains("No branches")
			mu.Lock()
			defer mu.Unlock()
			if !slices.Equal(expanded, []string{"logs"}) || !slices.Equal(picked, []string{"logs", "log", "log", "logs"}) {
				t.Fatalf("expansions=%v selections=%v", expanded, picked)
			}
		})
	}
}

func TestPilotTreeDisclosureUsesCellWidthAndRetriesRejectedLoad(t *testing.T) {
	var attempts, selections atomic.Int32
	p := New(t, WithSize(15, 4), WithClock(tui.NewVirtualClock(time.Time{})),
		WithSource(`return {view=ui.tree{id="tree",open_char="界",close_char="門",source="nodes",on_expand="expand",on_select="pick"}}`),
		WithState("nodes", []any{map[string]any{"id": "lazy", "text": "Branch", "lazy": true}}),
		WithHandlers(map[string]tui.ActionHandler{
			"expand": func(rt *tui.Runtime, _ any) error {
				if err := rt.Set("nodes", []any{map[string]any{"id": "lazy", "text": "Branch", "lazy": true,
					"children": []any{map[string]any{"id": "child", "text": "Child"}}}}); err != nil {
					return err
				}
				if attempts.Add(1) == 1 {
					return fmt.Errorf("load rejected")
				}
				return nil
			},
			"pick": func(*tui.Runtime, any) error { selections.Add(1); return nil },
		}))
	for i := 0; i < 2; i++ {
		p.ClickAt(2, 0)
		if i == 0 && strings.Contains(p.Text(), "Child") {
			t.Fatalf("rejected load leaked children: %q", p.Text())
		}
	}
	p.AssertContains("Child")
	p.Press("Left")
	if strings.Contains(p.Text(), "Child") || attempts.Load() != 2 || selections.Load() != 0 {
		t.Fatalf("disclosure activate/retry: attempts=%d selects=%d screen=%q", attempts.Load(), selections.Load(), p.Text())
	}
	p.Resize(1, 4)
	if strings.Contains(p.Line(0), "門") {
		t.Fatalf("two-cell disclosure was cut in half: %q", p.Line(0))
	}
}

func TestPilotTreeInlineExpandGoAndLua(t *testing.T) {
	var calls atomic.Int32
	goView := tui.RichTree(tui.TreeItemSpec{ID: "branch", Text: "Branch", Icon: "📁", Lazy: true, Expanded: true}).
		SetID("tree").ShowIcons(false).OnExpandItemErr(func(index int, value any) error {
		if index != 1 || value.(map[string]any)["id"] != "branch" {
			return fmt.Errorf("unexpected expansion index or value: %d %v", index, value)
		}
		calls.Add(1)
		return nil
	})
	p := New(t, WithSize(20, 4), WithClock(tui.NewVirtualClock(time.Time{})), WithView(goView))
	p.AssertContains("▸ Branch")
	p.Advance(time.Second)
	p.Press("Right", "Right", "Left", "Space")
	if calls.Load() != 2 {
		t.Fatalf("expected one expansion per open, got %d", calls.Load())
	}
	q := New(t, WithSize(20, 4), WithSource(`return {
		view=ui.tree{id="tree",source="nodes",on_expand="load",items={{id="branch",text="Branch",lazy=true,children={}}}},
		actions={load=function(event)
			if event.item_id~="branch" or event.index~=1 then error("bad expansion") end
			ui.set("nodes", {{id="branch",text="Branch",lazy=true,children={{id="child",text="Attached"}}}})
		end}
	}`))
	q.AssertContains("▸ Branch")
	q.Press("Right")
	q.AssertContains("Attached")
}
