package core

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestRectSidesAndBorderSides(t *testing.T) {
	a := Rect{X: 2, Y: 3, W: 10, H: 6}
	if a.Width() != 10 || a.Height() != 6 {
		t.Fatalf("Rect Width/Height = (%d, %d), want (10, 6)", a.Width(), a.Height())
	}
	b := Rect{X: 5, Y: 4, W: 12, H: 3}
	if got, want := a.Intersect(b), (Rect{X: 5, Y: 4, W: 7, H: 3}); got != want {
		t.Fatalf("Intersect = %+v, want %+v", got, want)
	}
	if got := a.Intersect(Rect{X: 50, Y: 50, W: 2, H: 2}); got.W != 0 || got.H != 0 {
		t.Fatalf("disjoint Intersect should have zero size, got %+v", got)
	}

	s := Sides{Top: 1, Right: 2, Bottom: 3, Left: 4}
	if s.Horizontal() != 6 || s.Vertical() != 4 {
		t.Fatalf("Sides totals wrong: h=%d v=%d", s.Horizontal(), s.Vertical())
	}
	if got := s.Add(Sides{Top: 1, Right: 1, Bottom: 1, Left: 1}); got != (Sides{2, 3, 4, 5}) {
		t.Fatalf("Sides.Add = %+v", got)
	}

	var empty BorderSides
	if empty.Any() || empty.All() || empty.Insets() != (Sides{}) {
		t.Fatalf("empty BorderSides unexpected: %+v", empty)
	}
	partial := BorderSides{Top: true, Left: true}
	if !partial.Any() || partial.All() || partial.Insets() != (Sides{Top: 1, Left: 1}) {
		t.Fatalf("partial BorderSides unexpected: %+v", partial)
	}
	full := BorderSides{Top: true, Right: true, Bottom: true, Left: true}
	if !full.Any() || !full.All() || full.Insets() != (Sides{1, 1, 1, 1}) {
		t.Fatalf("full BorderSides unexpected: %+v", full)
	}
}

func TestBorderGlyphsAndThemePresets(t *testing.T) {
	borders := []BorderGlyphs{SingleBorder, RoundedBorder, DoubleBorder, ThickBorder, ASCIIBorder}
	for i, bg := range borders {
		if bg.Top == 0 || bg.Bottom == 0 || bg.Left == 0 || bg.Right == 0 ||
			bg.TopLeft == 0 || bg.TopRight == 0 || bg.BottomLeft == 0 || bg.BottomRight == 0 {
			t.Fatalf("border preset %d has zero rune: %+v", i, bg)
		}
	}

	themes := []ThemePreset{
		DefaultTheme(),
		TokyoNightTheme(),
		CatppuccinTheme(),
		DraculaTheme(),
		NordTheme(),
	}
	for i, th := range themes {
		if th.Foreground == "" || th.Background == "" || th.FocusForeground == "" {
			t.Fatalf("theme preset %d has empty color: %+v", i, th)
		}
		resolved := ResolveThemeTokens(th)
		for _, tok := range []string{
			resolved.Foreground, resolved.Background, resolved.FocusForeground,
			resolved.AccentForeground, resolved.MutedForeground, resolved.BorderForeground, resolved.ErrorForeground,
			resolved.SurfaceBackground, resolved.PanelBackground, resolved.ElevatedBackground,
			resolved.SelectionForeground, resolved.SelectionBackground,
			resolved.SuccessForeground, resolved.WarningForeground, resolved.InfoForeground, resolved.DisabledForeground,
			resolved.FocusBorderForeground, resolved.ScrimColor,
			resolved.DiffAddForeground, resolved.DiffAddBackground, resolved.DiffRemoveForeground, resolved.DiffRemoveBackground, resolved.DiffContextForeground,
			resolved.SyntaxKeyword, resolved.SyntaxString, resolved.SyntaxComment, resolved.SyntaxNumber, resolved.SyntaxType, resolved.SyntaxFunction,
		} {
			if tok == "" {
				t.Fatalf("theme preset %d has unresolved empty token: %+v", i, resolved)
			}
		}
		if resolved.ScrimAlpha <= 0 || resolved.ScrimAlpha > 1 {
			t.Fatalf("theme preset %d invalid ScrimAlpha %v", i, resolved.ScrimAlpha)
		}
	}

	legacy := Theme{
		Foreground:       "#eeeeee",
		Background:       "#111111",
		FocusForeground:  "#00aaff",
		AccentForeground: "#ffaa00",
		MutedForeground:  "#777777",
		BorderForeground: "#444444",
		ErrorForeground:  "#ff3333",
	}
	resolvedLegacy := ResolveThemeTokens(legacy)
	if resolvedLegacy != ResolveThemeTokens(legacy) {
		t.Fatal("ResolveThemeTokens must be deterministic and comparable")
	}
	if resolvedLegacy.SurfaceBackground != "#111111" || resolvedLegacy.FocusBorderForeground != "#00aaff" ||
		resolvedLegacy.DisabledForeground != "#777777" || resolvedLegacy.DiffRemoveForeground != "#ff3333" ||
		resolvedLegacy.ScrimColor == "" || resolvedLegacy.ScrimAlpha != DefaultTheme().ScrimAlpha {
		t.Fatalf("unexpected legacy theme fallback: %+v", resolvedLegacy)
	}
	clamped := ResolveThemeTokens(Theme{ScrimAlpha: 2.5})
	if clamped.ScrimAlpha != 1 {
		t.Fatalf("expected ScrimAlpha clamped to 1, got %v", clamped.ScrimAlpha)
	}
}

func TestEstimateBytesValidateModelAndCloneCopyValue(t *testing.T) {
	samples := []any{
		nil,
		true,
		false,
		0,
		-42,
		int64(123456),
		3.5,
		"hello\n\"world\"\\",
		[]string{"a", "b"},
		[]any{1, "two", map[string]any{"ok": true}},
		map[string]any(nil),
	}
	for _, sample := range samples {
		got, err := EstimateBytes(sample)
		if err != nil {
			t.Fatalf("EstimateBytes(%#v) err = %v", sample, err)
		}
		raw, err := json.Marshal(sample)
		if err != nil {
			t.Fatalf("json.Marshal(%#v) err = %v", sample, err)
		}
		if got != len(raw) {
			t.Fatalf("EstimateBytes(%#v) = %d, want %d", sample, got, len(raw))
		}
	}

	if _, err := EstimateBytes(math.NaN()); err == nil {
		t.Fatal("expected NaN error from EstimateBytes")
	}
	if _, err := EstimateBytes(make(chan int)); err == nil {
		t.Fatal("expected unsupported type error from EstimateBytes")
	}
	cyclic := map[string]any{}
	cyclic["self"] = cyclic
	if _, err := EstimateBytes(cyclic); err == nil {
		t.Fatal("expected cycle/depth error from EstimateBytes")
	}

	if err := ValidateModel(map[string]any{"k": "v"}); err != nil {
		t.Fatalf("ValidateModel valid failed: %v", err)
	}
	tooMany := make(map[string]any, MaxModelKeys+1)
	for i := 0; i <= MaxModelKeys; i++ {
		tooMany[string(rune('a'+i%26))+strings.Repeat("x", i/26)] = true
	}
	if err := ValidateModel(tooMany); err == nil || !strings.Contains(err.Error(), "1024") {
		t.Fatalf("expected 1024 keys error, got %v", err)
	}
	if err := ValidateModel(map[string]any{"big": strings.Repeat("a", MaxText)}); err == nil {
		t.Fatal("expected size limit error")
	}

	orig := map[string]any{
		"slice": []any{"x", map[string]any{"y": 1}},
		"strs":  []string{"a", "b"},
		"bg":    RoundedBorder,
	}
	copied := CopyValue(orig).(map[string]any)
	copied["strs"].([]string)[0] = "z"
	copied["slice"].([]any)[1].(map[string]any)["y"] = 99
	if orig["strs"].([]string)[0] != "a" || orig["slice"].([]any)[1].(map[string]any)["y"] != 1 {
		t.Fatal("CopyValue mutated original")
	}

	if _, err := CloneValue(make(chan int)); err == nil || !strings.Contains(err.Error(), "unsupported Go type") {
		t.Fatalf("expected unsupported Go type error, got %v", err)
	}
	if CopyValue(make(chan int)) != nil {
		t.Fatal("CopyValue should return nil on error")
	}
	deep := any("leaf")
	for i := 0; i < 34; i++ {
		deep = []any{deep}
	}
	if _, err := CloneValue(deep); err == nil || !strings.Contains(err.Error(), "32") {
		t.Fatalf("expected depth limit error, got %v", err)
	}
}

func TestPropSidesAndNodeBorderSides(t *testing.T) {
	if got := PropSides(nil, "padding"); got != (Sides{}) {
		t.Fatalf("nil PropSides = %+v", got)
	}
	if got := PropSides(&Node{Props: map[string]any{"padding": -5}}, "padding"); got != (Sides{}) {
		t.Fatalf("negative scalar PropSides = %+v", got)
	}
	if got := PropSides(&Node{Props: map[string]any{"padding": 2}}, "padding"); got != (Sides{2, 2, 2, 2}) {
		t.Fatalf("scalar PropSides = %+v", got)
	}
	if got := PropSides(&Node{Props: map[string]any{"padding": []int{1, 3}}}, "padding"); got != (Sides{1, 3, 1, 3}) {
		t.Fatalf("2-elem PropSides = %+v", got)
	}
	if got := PropSides(&Node{Props: map[string]any{"margin": []any{1, 2, 3, 4}}}, "margin"); got != (Sides{1, 2, 3, 4}) {
		t.Fatalf("4-elem PropSides = %+v", got)
	}
	n := &Node{Props: map[string]any{
		"padding":      map[string]any{"x": 4, "y": 2, "top": 1},
		"padding_x":    5,
		"padding_left": 9,
	}}
	if got := PropSides(n, "padding"); got != (Sides{Top: 1, Right: 5, Bottom: 2, Left: 9}) {
		t.Fatalf("override PropSides = %+v", got)
	}

	if got := NodeBorderSides(nil); got != (BorderSides{}) {
		t.Fatalf("nil NodeBorderSides = %+v", got)
	}
	if got := NodeBorderSides(&Node{Type: "panel"}); !got.All() {
		t.Fatalf("panel default borders = %+v", got)
	}
	if got := NodeBorderSides(&Node{Type: "panel", Props: map[string]any{"border": false}}); got.Any() {
		t.Fatalf("panel border=false = %+v", got)
	}
	if got := NodeBorderSides(&Node{Type: "box", Props: map[string]any{"border": "rounded", "border_bottom": false}}); got != (BorderSides{Top: true, Right: true, Bottom: false, Left: true}) {
		t.Fatalf("rounded with bottom=false = %+v", got)
	}
	if got := NodeBorderSides(&Node{Type: "box", Props: map[string]any{"border": "none"}}); got.Any() {
		t.Fatalf("border=none = %+v", got)
	}
	if got := NodeBorderSides(&Node{Type: "box", Props: map[string]any{"border_sides": map[string]any{"top": true, "left": true}}}); got != (BorderSides{Top: true, Left: true}) {
		t.Fatalf("border_sides map = %+v", got)
	}
}

func TestTraversalAutoAssignAndValidateTree(t *testing.T) {
	if got := slices.Collect(Ordered(nil)); len(got) != 0 {
		t.Fatalf("Ordered(nil) = %v", got)
	}
	if got := slices.Collect(VisibleNodes(nil)); len(got) != 0 {
		t.Fatalf("VisibleNodes(nil) = %v", got)
	}
	if got := SortedChildren(nil); got != nil {
		t.Fatalf("SortedChildren(nil) = %v", got)
	}

	a := (&Node{Type: "box"}).SetID("a").Prop("z_index", 2)
	b := (&Node{Type: "box"}).SetID("b")
	c := (&Node{Type: "box", Children: []*Node{{Type: "text", ID: "hid"}}}).SetID("c").Prop("hidden", true)
	d := (&Node{Type: "box"}).SetID("d")
	root := (&Node{Type: "column"}).SetID("root").Add(a, b, c, d)

	if got := slices.Collect(Ordered(root)); !slices.Equal(got, []*Node{root, a, b, c, c.Children[0], d}) {
		t.Fatalf("Ordered mismatch: %v", got)
	}
	if got := slices.Collect(VisibleNodes(root)); !slices.Equal(got, []*Node{root, b, d, a}) {
		t.Fatalf("VisibleNodes mismatch: %v", got)
	}
	if got := SortedChildren(root); &got[0] == &root.Children[0] {
		t.Fatal("unsorted children should be cloned")
	}

	sortedRoot := &Node{Children: []*Node{b, d}}
	if got := SortedChildren(sortedRoot); &got[0] != &sortedRoot.Children[0] {
		t.Fatal("already sorted children should reuse slice")
	}

	autoRoot := (&Node{Type: "column"}).Add(
		(&Node{Type: "input"}).Prop("bind", "name"),
		(&Node{Type: "button"}).Prop("on_click", "save"),
		&Node{Type: "text"},
		(&Node{Type: "button"}).Prop("on_click", "save"),
	)
	AutoAssignIDs(autoRoot)
	wantIDs := []string{"root.input_name", "root.button_save", "root.text_2", "root.button_save_2"}
	for i, want := range wantIDs {
		if autoRoot.Children[i].ID != want {
			t.Fatalf("child %d ID = %q, want %q", i, autoRoot.Children[i].ID, want)
		}
	}
	if FindNode(autoRoot, "root.button_save_2") != autoRoot.Children[3] {
		t.Fatal("FindNode failed")
	}
	cloned := CloneNode(autoRoot)
	if cloned == autoRoot || cloned.Children[0] == autoRoot.Children[0] {
		t.Fatal("CloneNode aliased nodes")
	}

	ids, err := ValidateTree(autoRoot)
	if err != nil || len(ids) != 5 {
		t.Fatalf("ValidateTree failed: ids=%d err=%v", len(ids), err)
	}
	if _, err := ValidateTree(&Node{Type: "nope"}); err == nil {
		t.Fatal("expected unknown component error")
	}
	if _, err := ValidateTree(&Node{Type: "input"}); err == nil {
		t.Fatal("expected missing id error for input")
	}
	dup := (&Node{Type: "column"}).SetID("dup").Add((&Node{Type: "text"}).SetID("dup"))
	if _, err := ValidateTree(dup); err == nil {
		t.Fatal("expected duplicate id error")
	}
	if _, err := ValidateTree(&Node{Type: "text", ID: strings.Repeat("x", MaxIDBytes+1)}); err == nil {
		t.Fatal("expected id length error")
	}
	hookErr := errors.New("custom check")
	_, err = ValidateTree(&Node{Type: "text", ID: "t"}, func(*Node) error { return hookErr })
	var ne *NodeError
	if !errors.As(err, &ne) || !errors.Is(err, hookErr) {
		t.Fatalf("expected wrapped NodeError, got %T %v", err, err)
	}
}

func TestValidateTreeProps(t *testing.T) {
	invalidCases := []*Node{
		nil,
		{Type: "text", ID: "bad_pct", Props: map[string]any{"width": "20000%"}},
		{Type: "text", ID: "bad_dir", Props: map[string]any{"direction": "diag"}},
		{Type: "text", ID: "bad_align", Props: map[string]any{"align": "middle"}},
		{Type: "text", ID: "bad_just", Props: map[string]any{"justify": "around"}},
		{Type: "text", ID: "bad_pos", Props: map[string]any{"position": "fixed"}},
		{Type: "text", ID: "bad_border", Props: map[string]any{"border": "wavy"}},
		{Type: "text", ID: "bad_bsides", Props: map[string]any{"border_sides": "all"}},
		{Type: "text", ID: "bad_bglyph", Props: map[string]any{"border_glyphs": "single"}},
		{Type: "text", ID: "bad_bool", Props: map[string]any{"bold": "yes"}},
		{Type: "text", ID: "bad_nav", Props: map[string]any{"nav": map[string]any{"north": "x"}}},
		{Type: "text", ID: "bad_km", Props: map[string]any{"keymap": map[string]any{"a": 1}}},
		{Type: "text", ID: "bad_z", Props: map[string]any{"z_index": math.NaN()}},
		{Type: "text", ID: "bad_spans", Props: map[string]any{"spans": []any{map[string]any{"unknown": 1}}}},
		{Type: "text", ID: "bad_items", Props: map[string]any{"items": "not-slice"}},
		{Type: "text", ID: "bad_pad", Props: map[string]any{"padding": Sides{Top: -1}}},
		{Type: "text", ID: "bad_prop", Props: map[string]any{"unknown_prop": 1}},
	}
	for i, n := range invalidCases {
		if _, err := ValidateTree(n); err == nil {
			t.Fatalf("case %d unexpectedly succeeded: %+v", i, n)
		}
	}
}

func TestPropSidesExtendedAndNil(t *testing.T) {
	if got := PropSides(nil, "padding"); got != (Sides{}) {
		t.Fatalf("nil node sides = %+v", got)
	}
	n := &Node{
		Type: "box",
		Props: map[string]any{
			"p_f64":   []float64{1, 2, 3},
			"p_empty": []int{},
		},
	}
	if got := PropSides(n, "p_f64"); got != (Sides{Top: 1, Right: 2, Bottom: 3, Left: 2}) {
		t.Fatalf("[]float64 3-elem sides = %+v", got)
	}
	if got := PropSides(n, "p_empty"); got != (Sides{}) {
		t.Fatalf("empty sides = %+v", got)
	}
}

func TestEstimateBytesAndValidateModelExtended(t *testing.T) {
	n, err := EstimateBytes(map[string]any{
		"f32":    float32(1.5),
		"glyphs": SingleBorder,
		"empty":  []string(nil),
	})
	if err != nil || n <= 0 {
		t.Fatalf("EstimateBytes failed: n=%d err=%v", n, err)
	}
	if _, err := EstimateBytes(float32(math.NaN())); err == nil {
		t.Fatal("expected NaN float32 error")
	}

	hugeSlice := make([]string, 2048)
	for i := range hugeSlice {
		hugeSlice[i] = strings.Repeat("a", 1024)
	}
	if err := ValidateModel(map[string]any{"big": hugeSlice}); err == nil {
		t.Fatal("expected ValidateModel error for >1MiB []string")
	}

	manyKeys := make(map[string]any, MaxModelKeys+1)
	for i := range MaxModelKeys + 1 {
		manyKeys[string(rune('a'+i%26))+strings.Repeat("x", 4)+json.Number(string(rune('0'+i%10))).String()+string(rune(i))] = i
	}
	if len(manyKeys) > MaxModelKeys {
		if err := ValidateModel(manyKeys); err == nil {
			t.Fatal("expected ValidateModel error for >1024 keys")
		}
	}
}

func BenchmarkEstimateBytes(b *testing.B) {
	data := map[string]any{
		"title": "Dashboard",
		"items": []string{"alpha", "beta", "gamma", "delta"},
		"meta":  map[string]any{"page": 1, "ok": true, "ratio": 0.75},
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := EstimateBytes(data); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateModelLargeReject(b *testing.B) {
	big := make([]string, 4096)
	for i := range big {
		big[i] = strings.Repeat("x", 1024)
	}
	data := map[string]any{"big": big}
	b.ReportAllocs()
	for b.Loop() {
		if err := ValidateModel(data); err == nil {
			b.Fatal("expected size limit error")
		}
	}
}

func BenchmarkPropSides(b *testing.B) {
	n := &Node{
		Type: "box",
		Props: map[string]any{
			"padding": []int{1, 2, 3, 4},
		},
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = PropSides(n, "padding")
	}
}

func TestCoreCloneValueFloat32(t *testing.T) {
	v32, err := CloneValue(float32(2.5))
	if err != nil || v32 != float32(2.5) {
		t.Fatalf("CloneValue float32 = %v, %v", v32, err)
	}
}

func TestHeadlessNeutralContractFixture(t *testing.T) {
	item := ScopeNode((&Node{Type: "column"}).SetID("card").Add(
		(&Node{Type: "text"}).SetID("title").Prop("text", "Neutral Item"),
		(&Node{Type: "button"}).SetID("btn").Prop("text", "Run").Prop("on_click", "run"),
	), "row_1")
	root := (&Node{Type: "column"}).SetID("root").Add(item)
	ids, err := ValidateTree(root)
	if err != nil {
		t.Fatalf("ValidateTree failed on neutral fixture: %v", err)
	}
	if ids[ScopedID("row_1", "btn")] == nil {
		t.Fatal("scoped neutral node not indexed")
	}
	schema, ok := LookupComponentSchema("button")
	if !ok || !schema.Focusable || !schema.RequiresID {
		t.Fatalf("unexpected button schema: %+v", schema)
	}
	var executed []Command
	guard := CommandGuard(func(cmd Command) error {
		if cmd.ID == "deny" {
			return errors.New("blocked by neutral guard")
		}
		executed = append(executed, cmd)
		return nil
	})
	if err := guard(Command{ID: "run", Origin: OriginWidget, NodeID: ScopedID("row_1", "btn")}); err != nil {
		t.Fatalf("allowed neutral command failed: %v", err)
	}
	if err := guard(Command{ID: "deny", Origin: OriginIPC}); err == nil {
		t.Fatal("expected neutral guard rejection")
	}
	model := map[string]any{"count": 1, "tags": []string{"ok"}}
	if err := ValidateModel(model); err != nil {
		t.Fatalf("ValidateModel failed: %v", err)
	}
	if len(executed) != 1 || executed[0].ID != "run" {
		t.Fatalf("unexpected command trace: %+v", executed)
	}
}
