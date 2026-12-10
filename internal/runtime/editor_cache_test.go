package runtime

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/gdamore/tcell/v2"
)

func TestEditorCacheSurvivesResizeAndViewReconciliation(t *testing.T) {
	r, err := LoadViewFunc(func(r *Runtime) *widgets.Node {
		return widgets.Column(widgets.Textarea("draft").SetID("edit").AutoHeight(true), widgets.Text(r.String("status", "")))
	}, map[string]any{"draft": "界éa\nz"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(10, 7); err != nil {
		t.Fatal(err)
	}
	visual := func() *editors.VisualLayout {
		n, s := r.Nodes["edit"], r.State["edit"]
		return editors.Visual(n, s, editors.Rect(n, s).W, true)
	}
	warm := visual()
	if err := r.Resize(2, 7); err != nil {
		t.Fatal(err)
	}
	narrow := visual()
	if narrow == warm || len(narrow.Rows) <= len(warm.Rows) || &narrow.Clusters[0] != &warm.Clusters[0] {
		t.Fatal("resize should rebuild rows, not graphemes")
	}
	if err := r.Set("status", "ready"); err != nil {
		t.Fatal(err)
	}
	if got := r.State["edit"].Clusters; len(got) == 0 || &got[0] != &warm.Clusters[0] {
		t.Fatal("unrelated view transaction discarded the grapheme index")
	}
	if err := r.Paste("👩‍💻"); err != nil {
		t.Fatal(err)
	}
	s := r.State["edit"]
	if s.IndexedValue != "👩‍💻界éa\nz" || !slices.Equal(s.Clusters, []string{"👩‍💻", "界", "é", "a", "\n", "z"}) || s.Cursor != 1 {
		t.Fatalf("edit published a stale index or cursor: %q / %d", s.Clusters, s.Cursor)
	}
	if err := r.Set("draft", "я\r\n🇫🇮"); err != nil {
		t.Fatal(err)
	}
	s = r.State["edit"]
	if !slices.Equal(s.EditorClusters(), []string{"я", "\r\n", "🇫🇮"}) || s.Anchor != -1 {
		t.Fatalf("model replacement did not reset the index and selection: %q / %d", s.Clusters, s.Anchor)
	}
	if !slices.Equal(warm.Clusters, []string{"界", "é", "a", "\n", "z"}) {
		t.Fatalf("published edits mutated a shared index: %q", warm.Clusters)
	}
}

func TestMaskedEditorDiagnosticKeepsCauseAndSnapshotOmitsValue(t *testing.T) {
	const secret = "hidden-value-界"
	cause := errors.New(secret)
	r, err := LoadNode(widgets.Input("draft").SetID("edit").Echo("none").OnSubmit("submit"), map[string]any{"draft": secret}, map[string]GoActionFunc{
		"submit": func(_ *Runtime, args map[string]any) error {
			if args["value"] != secret {
				t.Fatalf("trusted callback did not receive input: %v", args)
			}
			return cause
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	err = r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
	if !errors.Is(err, cause) || strings.Contains(err.Error(), secret) {
		t.Fatalf("masked error must retain the cause without reporting it: %v", err)
	}
	snapshot, err := r.Snapshot()
	if err != nil || strings.Contains(string(snapshot), secret) || !strings.Contains(string(snapshot), `"edit"`) {
		t.Fatalf("invalid or unmasked snapshot: %s, %v", snapshot, err)
	}
}
