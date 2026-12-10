package runtime

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestViewFuncEscWithoutOnCloseLegacyAndDevDiagnostic(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Box(
			widgets.Input("").SetID("base_in"),
			widgets.Modal("dlg", "Legacy", widgets.Input("").SetID("dlg_in")).Layer(core.LayerDialog),
		).SetID("root")
	}, map[string]any{"tick": 0}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if r.ActiveModalID() != "dlg" {
		t.Fatalf("ActiveModalID = %q, want dlg", r.ActiveModalID())
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEscape, 0, 0)); err != nil {
		t.Fatalf("Esc failed: %v", err)
	}
	if r.ActiveModalID() != "" {
		t.Fatalf("expected legacy hidden patch to close modal, ActiveModalID=%q", r.ActiveModalID())
	}
	if diag := r.DevDiagnostic(); !strings.Contains(diag, "without on_close") {
		t.Fatalf("expected dev diagnostic for ViewFunc without on_close, got %q", diag)
	}
	if err := r.Set("tick", 1); err != nil {
		t.Fatal(err)
	}
	if r.ActiveModalID() != "dlg" {
		t.Fatalf("expected legacy D3 behavior: next Set re-shows modal, got %q", r.ActiveModalID())
	}
}

func TestOnCloseContractLatchRefusalRollbackAndCloseOnEscFalse(t *testing.T) {
	calls := 0
	var lastID, lastReason string
	failClose := false
	useAsync := true
	allowCloseOnFinish := false
	releaseCh := make(chan struct{}, 4)

	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		children := []*widgets.Node{
			widgets.Input("").SetID("base_in"),
		}
		if rt.Bool("open") {
			children = append(children,
				widgets.Modal("dlg", "Confirm",
					widgets.Input("").SetID("dlg_in"),
				).Layer(core.LayerDialog).OnClose("handle_close").CloseOnBackdrop(true).CloseOnEsc(rt.Bool("close_on_esc", true)),
			)
		}
		return widgets.Box(children...).SetID("root")
	}, map[string]any{"open": true, "close_on_esc": true}, map[string]GoActionFunc{
		"handle_close": func(rt *Runtime, payload map[string]any) error {
			calls++
			lastID, _ = payload["id"].(string)
			lastReason, _ = payload["reason"].(string)
			if failClose {
				return errors.New("close failed")
			}
			if useAsync {
				return rt.StageEffect(Effect{
					Action: "close_finish",
					Work: func(ctx context.Context) (map[string]any, error) {
						select {
						case <-releaseCh:
							return map[string]any{"allow": allowCloseOnFinish}, nil
						case <-ctx.Done():
							return nil, ctx.Err()
						}
					},
				})
			}
			if allowCloseOnFinish {
				return rt.Set("open", false)
			}
			return nil
		},
		"close_finish": func(rt *Runtime, payload map[string]any) error {
			if allow, _ := payload["allow"].(bool); allow {
				return rt.Set("open", false)
			}
			return nil
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	esc := tcell.NewEventKey(tcell.KeyEscape, 0, 0)

	if err := r.Set("close_on_esc", false); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(esc); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatalf("close_on_esc=false should not invoke on_close, calls=%d", calls)
	}
	if err := r.Set("close_on_esc", true); err != nil {
		t.Fatal(err)
	}

	failClose = true
	if err := r.Key(esc); err == nil || !strings.Contains(err.Error(), "close failed") {
		t.Fatalf("expected rollback error, got %v", err)
	}
	if calls != 1 || lastID != "dlg" || lastReason != "esc" {
		t.Fatalf("unexpected payload on first Esc: calls=%d id=%q reason=%q", calls, lastID, lastReason)
	}
	failClose = false

	if err := r.Key(esc); err != nil {
		t.Fatalf("second Esc after rollback failed: %v", err)
	}
	if err := r.requestModalClose("dlg", "backdrop"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(esc); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(esc); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("latch failed to suppress repeated Esc during pending effect: calls=%d want 2", calls)
	}

	allowCloseOnFinish = false
	releaseCh <- struct{}{}
	res := <-r.TaskResults()
	if err := r.HandleTask(res); err != nil {
		t.Fatalf("HandleTask refusal failed: %v", err)
	}
	if r.ActiveModalID() != "dlg" {
		t.Fatalf("modal should remain open after refusal, ActiveModalID=%q", r.ActiveModalID())
	}

	useAsync = false
	allowCloseOnFinish = false
	if err := r.requestModalClose("dlg", "backdrop"); err != nil {
		t.Fatal(err)
	}
	if calls != 3 || lastReason != "backdrop" {
		t.Fatalf("latch did not release for backdrop after refusal: calls=%d reason=%q", calls, lastReason)
	}

	allowCloseOnFinish = true
	if err := r.Key(esc); err != nil {
		t.Fatal(err)
	}
	if calls != 4 || r.ActiveModalID() != "" || r.Focus != "base_in" {
		t.Fatalf("expected modal closed via on_close: calls=%d modal=%q focus=%q", calls, r.ActiveModalID(), r.Focus)
	}
}

func TestLuaOnCloseContract(t *testing.T) {
	const src = `
local ui = require("ui")
return {
	view = ui.box {
		id = "root",
		ui.input { id = "base_in" },
		ui.overlay {
			id = "dlg",
			modal = true,
			on_close = "on_dlg_close",
			ui.input { id = "dlg_in" },
		},
	},
	actions = {
		on_dlg_close = function(e)
			ui.set("closed_id", e.id)
			ui.set("closed_reason", e.reason)
			ui.patch("dlg", { hidden = true })
		end,
	},
}
`
	r, err := Load(src)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.Key(tcell.NewEventKey(tcell.KeyEscape, 0, 0)); err != nil {
		t.Fatalf("Lua Esc failed: %v", err)
	}
	if r.String("closed_id") != "dlg" || r.String("closed_reason") != "esc" || r.ActiveModalID() != "" || r.Focus != "base_in" {
		t.Fatalf("Lua on_close mismatch: id=%q reason=%q modal=%q focus=%q",
			r.String("closed_id"), r.String("closed_reason"), r.ActiveModalID(), r.Focus)
	}
}
