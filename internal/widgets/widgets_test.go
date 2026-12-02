package widgets

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func TestValidateTreePropsAndNodeBuilders(t *testing.T) {
	valid := (&Node{Type: "column"}).SetID("root").
		Prop("direction", "column").
		Align("center").
		Justify("space-between").
		Padding(1).
		Margin(1).
		Gap(1).
		Border(core.BorderSides{Top: true, Bottom: true}).
		Prop("border_sides", core.BorderSides{Top: true, Bottom: true}).
		Add(
			(&Node{Type: "text"}).SetID("t1").
				Text("hi").
				FG("#ffffff").
				BG("#000000").
				Bold(true).
				Wrap(true).
				Prop("align_self", "stretch").
				ZIndex(1).
				Prop("width", "50%").
				Prop("height", "auto").
				Prop("padding", core.Sides{Top: 1, Left: 2}).
				Prop("margin", []int{1, 2}).
				Prop("border_glyphs", core.ThickBorder).
				Prop("border_top", true).
				Prop("spans", []any{map[string]any{"text": "hi", "fg": "red", "bg": "black", "bold": true}}).
				Nav("u", "d", "l", "r").
				Keymap(map[string]string{"enter": "go"}),
			(&Node{Type: "button"}).SetID("b1").
				Plain().
				Prefix("[").
				Suffix("]").
				Gradient("red", "blue").
				OnClickDo(func() {}).
				KeyDo("x", func() {}),
			(&Node{Type: "list"}).SetID("l1").
				Items("a", "b").
				SelectedFG("white").
				SelectedBG("blue").
				SelectedBold(true).
				Filterable(true),
			(&Node{Type: "paginator"}).SetID("p1").Page(1, 0, 10),
		)
	if _, err := ValidateTree(valid); err != nil {
		t.Fatalf("ValidateTree(valid) failed: %v", err)
	}
}

func TestNodeBuildersExtended(t *testing.T) {
	n := (&Node{Type: "box"}).
		Bind("m.val").
		Source("m.items").
		Textf("hi %d", 1).
		Title("hdr").
		Placeholder("ph").
		Width(20).
		Height(10).
		Size(20, 10).
		MinWidth(2).
		MaxWidth(20).
		MinHeight(1).
		MaxHeight(10).
		Grow(1).
		Shrink(1).
		Flex(2).
		Padding(1).
		Margin(1).
		Gap(1).
		Border("rounded").
		BorderStyle("double").
		BorderFG("#fff").
		BorderBG("#000").
		BorderColor("#fff", "#000").
		BorderGlyphs(core.RoundedBorder).
		TitleFG("#aaa").
		ButtonStyle("filled").
		Plain().
		Filled().
		Chevrons().
		Parens().
		CursorPrefix("> ").
		Focusable(true).
		FG("#111").
		BG("#222").
		Color("#111", "#222").
		Bold(true).
		Align("center").
		Justify("between").
		Hidden(false).
		Disabled(true).
		Modal(true).
		Backdrop("dim").
		CloseOnEsc(true).
		ZIndex(3).
		Top(1).
		Right(2).
		Bottom(3).
		Left(4).
		Wrap(true).
		WrapMode("word").
		Absolute(1, 2).
		Inset(1, 2, 3, 4).
		Echo("password").
		Masked(true).
		CharLimit(32).
		MaxLength(64).
		ValidationPattern("^[a-z]+$").
		MultiSelect(true).
		ItemHeight(2).
		ShowIcons(true).
		ShowHidden(false).
		CurrentDir("/tmp").
		NavUp("u").
		NavDown("d").
		NavLeft("l").
		NavRight("r").
		Nav("u", "d", "l", "r").
		OnClick("act").
		OnChange("chg").
		OnSubmit("sub").
		OnSelect("sel").
		OnNavigate("nav").
		OnTimeout("to").
		OnKey("k").
		OnChangeText(func(string) {}).
		OnSubmitText(func(string) {}).
		OnSelectItem(func(int, any) {}).
		OnTimeoutDo(func() {}).
		Key("q", "quit").
		Keymap(map[string]string{"x": "y"}).
		Selected(1).
		Running(true).
		Percent(0.5).
		ShowPercentage(true).
		ShowHeader(true).
		ShowLineNumbers(true).
		SoftWrap(true).
		Mode("spinner").
		Preset("dots").
		Duration(250).
		Interval(100)

	if len(n.Props) == 0 {
		t.Fatal("expected populated props")
	}
	_ = time.Millisecond
}

func TestBuilderPropsValidationDeepCloneAndBoundedIDs(t *testing.T) {
	root := (&Node{Type: "column"}).SetID("root").Add(
		(&Node{Type: "panel"}).SetID("dlg").Modal(true).Backdrop("dim").CloseOnEsc(false),
		(&Node{Type: "list"}).SetID("lst").Items("a", "b").MultiSelect(true).ItemHeight(2).Selected(1),
		(&Node{Type: "filepicker"}).SetID("fp").ShowIcons(true).CurrentDir("/work").Prop("items", []any{
			map[string]any{"text": "a.go", "path": "/work/a.go"},
		}),
		(&Node{Type: "box"}).SetID("padbox").Prop("padding", []float64{1, 2}).Prop("margin", []int{1, 2, 3, 4}),
	)
	if _, err := ValidateTree(root); err != nil {
		t.Fatalf("ValidateTree failed on builder props: %v", err)
	}

	clonedPad := CloneNode(root.Children[3])
	clonedPad.Props["padding"].([]float64)[0] = 99
	rootFp := root.Children[2]
	clonedFp := CloneNode(rootFp)
	clonedFp.Props["items"].([]any)[0].(map[string]any)["text"] = "changed"
	if root.Children[3].Props["padding"].([]float64)[0] != 1 {
		t.Fatal("CloneNode aliased []float64 padding slice")
	}
	if rootFp.Props["items"].([]any)[0].(map[string]any)["text"] != "a.go" {
		t.Fatal("CloneNode aliased nested items slice/map")
	}

	deep := &Node{Type: "box"}
	cur := deep
	for i := 0; i < 25; i++ {
		child := &Node{Type: "box"}
		cur.Children = []*Node{child}
		cur = child
	}
	AutoAssignIDs(deep)
	ids, err := ValidateTree(deep)
	if err != nil {
		t.Fatalf("ValidateTree failed after AutoAssignIDs on deep tree: %v", err)
	}
	for id := range ids {
		if len(id) > core.MaxIDBytes {
			t.Fatalf("generated id exceeded MaxIDBytes: %d", len(id))
		}
	}

	for _, invalid := range []*Node{
		{Type: "input", Props: map[string]any{"disabled": true}},
		{Type: "button", Props: map[string]any{"hidden": true}},
		{Type: "timer", Props: map[string]any{"hidden": true}},
		{Type: "list", Props: map[string]any{"disabled": true}},
	} {
		if _, err := ValidateTree(invalid); err == nil {
			t.Fatalf("expected missing id error for %s", invalid.Type)
		}
	}

	reg := DefaultRegistry()
	for _, typ := range core.KnownComponentTypes() {
		if _, ok := reg.Lookup(typ); !ok {
			t.Fatalf("DefaultRegistry missing component %q", typ)
		}
	}
	scoped := Column(Button("Save").SetID("save")).SetID("row").Scope("card_1")
	if scoped.ID != "card_1.row" || scoped.Children[0].ID != "card_1.save" {
		t.Fatalf("Scope failed: root=%q child=%q", scoped.ID, scoped.Children[0].ID)
	}
}
