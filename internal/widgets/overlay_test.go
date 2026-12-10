package widgets

import "testing"

func TestBuildOverlayIndexLegacyModalOrderAndCaching(t *testing.T) {
	baseBtn := Button("Base").SetID("base_btn")
	m1Btn := Button("M1").SetID("m1_btn")
	m2Btn := Button("M2").SetID("m2_btn")
	m1 := Overlay(m1Btn).SetID("m1").Modal(true).ZIndex(5)
	m2 := Overlay(m2Btn).SetID("m2").Modal(true).ZIndex(2)
	hiddenModal := Overlay(Button("H").SetID("h_btn")).SetID("mh").Modal(true).Hidden(true).ZIndex(99)
	root := Column(baseBtn, m1, m2, hiddenModal).SetID("root")

	idx := BuildOverlayIndex(root, 7, 11)
	if !idx.Matches(root, 7, 11) {
		t.Fatal("expected OverlayIndex.Matches true for same root/rev/scroll")
	}
	if idx.Matches(root, 8, 11) || idx.Matches(root, 7, 12) {
		t.Fatal("expected OverlayIndex.Matches false when rev or scroll changes")
	}
	if len(idx.Entries) != 1 || idx.Entries[0].Node != root {
		t.Fatalf("expected single base entry in legacy mode, got %d", len(idx.Entries))
	}
	if got := idx.ActiveModal(); got != m1 {
		t.Fatalf("ActiveModal = %v, want m1 (higher sibling z_index)", got)
	}
	if got := idx.ActiveModalID(); got != "m1" {
		t.Fatalf("ActiveModalID = %q, want m1", got)
	}
	if got := idx.ActiveScope(); got != m1 {
		t.Fatalf("ActiveScope = %v, want m1", got)
	}
	if !idx.InScope(m1Btn) || idx.InScope(baseBtn) || idx.InScope(m2Btn) {
		t.Fatal("InScope mismatch for active legacy modal")
	}

	m1.Hidden(true)
	idx2 := BuildOverlayIndex(root, 8, 11)
	if got := idx2.ActiveModal(); got != m2 {
		t.Fatalf("ActiveModal after hiding m1 = %v, want m2", got)
	}
	if !idx2.InScope(m2Btn) || idx2.InScope(baseBtn) {
		t.Fatal("InScope mismatch for m2")
	}

	m2.Hidden(true)
	idx3 := BuildOverlayIndex(root, 9, 11)
	if idx3.ActiveModal() != nil || idx3.ActiveModalID() != "" || idx3.ActiveScope() != root {
		t.Fatalf("expected root scope when all modals hidden, got modal=%v scope=%v", idx3.ActiveModal(), idx3.ActiveScope())
	}
	if !idx3.InScope(baseBtn) {
		t.Fatal("expected baseBtn in root scope")
	}
}
