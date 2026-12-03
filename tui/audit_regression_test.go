package tui_test

import (
	"errors"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestManagedHeadlessRecoversInitialViewPanic(t *testing.T) {
	err := tui.NewProgram(tui.WithCheck(), tui.WithViewFunc(func(*tui.Runtime) *tui.Node {
		panic("initial view")
	})).Run()
	if !errors.Is(err, tui.ErrPanicRecovered) {
		t.Fatalf("initial view panic: %v", err)
	}
}

func TestFailedGoActionRestoresRuntimeSettings(t *testing.T) {
	var observed bool
	r, err := tui.LoadView(tui.Text("test"), tui.WithTheme(tui.NordTheme()))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	clipboard := r.Clipboard()
	r.On("fail", func(r *tui.Runtime, _ any) error {
		r.SetTheme(tui.DraculaTheme())
		r.SetClipboard(tui.NewOSC52Clipboard(nil))
		r.AddStateObserver(func(string, any, any) { observed = true })
		r.SetCommandGuard(func(tui.Command) error { return errors.New("deny") })
		return errors.New("rollback")
	})
	if err := r.Action("fail", nil); err == nil {
		t.Fatal("expected action failure")
	}
	r.On("ok", func(r *tui.Runtime, _ any) error { return r.Set("key", "value") })
	if err := r.Action("ok", nil); err != nil {
		t.Fatal(err)
	}
	if r.Theme() != tui.NordTheme() || r.Clipboard() != clipboard || observed {
		t.Fatalf("failed action changed runtime settings: theme=%+v observed=%v", r.Theme(), observed)
	}
}
