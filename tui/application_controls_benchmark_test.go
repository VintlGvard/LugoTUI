package tui_test

import (
	"strconv"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkApplicationControlsFrame(b *testing.B) {
	choices := make([]tui.ChoiceOption, 64)
	for i := range choices {
		choices[i] = tui.ChoiceOption{Value: strconv.Itoa(i), Label: "Режим " + strconv.Itoa(i)}
	}
	view := tui.Column(
		tui.Row(tui.Divider("Preferences"), tui.Badge("Ready", "success")),
		tui.Form(
			tui.Row(tui.Checkbox("enabled", "Enabled").Checked(true), tui.Switch("preview", "Preview")),
			tui.RadioGroup("mode", choices...).Value("0").Axis("horizontal").Height(1),
			tui.Select("choice", choices...).Value("3").Filterable(true),
			tui.Tabs(
				tui.Tab("overview", "Overview", tui.Split(tui.Text("界 Details"), tui.Text("Summary")).MinSize(6)),
				tui.Tab("advanced", "Advanced", tui.Text("Advanced settings")),
			).Active("overview").Height(5),
			tui.FormSummary(), tui.Row(tui.FormSubmit("Save"), tui.FormCancel("Cancel")),
		).SetID("settings"),
	)
	for _, mode := range []string{"retained", "mount-and-frame"} {
		b.Run(mode, func(b *testing.B) {
			s := tcell.NewSimulationScreen("UTF-8")
			if err := s.Init(); err != nil {
				b.Fatal(err)
			}
			defer s.Fini()
			s.SetSize(100, 28)
			load := func() *tui.Runtime {
				r, err := tui.LoadView(view)
				if err != nil {
					b.Fatal(err)
				}
				return r
			}
			b.ReportAllocs()
			if mode == "retained" {
				r := load()
				defer r.Close()
				r.Draw(s, "")
				for b.Loop() {
					r.Draw(s, "")
				}
				return
			}
			for b.Loop() {
				r := load()
				r.Draw(s, "")
				r.Close()
			}
		})
	}
}
