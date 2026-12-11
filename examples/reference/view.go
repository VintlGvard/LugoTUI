package main

import lugo "github.com/VintlGvard/LugoTUI"

const (
	seafoam = "#90d6c9"
	muted   = "#9cabb9"
	deck    = "#132331"
)

var harborTheme = lugo.Theme{
	Foreground: "#dbe7ee", Background: "#0c1822", BorderForeground: "#536e82",
	FocusForeground: seafoam, AccentForeground: seafoam, MutedForeground: muted,
	PanelBackground: deck, ElevatedBackground: "#204254", WarningForeground: "#f4c47b",
	ScrimColor: "#050a0e", ScrimAlpha: 0.45,
}

var harborKeys = []lugo.KeyBinding{
	lugo.NewKeyBinding([]string{"F2"}, "open_palette", "Open commands"),
	lugo.NewKeyBinding([]string{"F3 r"}, "open_handoff", "Open watch handoff").WithCategory("Deck"),
	lugo.NewKeyBinding([]string{"F4"}, "replay_report", "Replay a watch report").WithCategory("Field log"),
}

func goFrame() *lugo.Node {
	return lugo.Column(
		lugo.Row(
			lugo.Text("HARBOR LOG").Bold(true).FG(seafoam).Grow(1),
			lugo.Badge("PIER 07", "info"),
			lugo.Button("F2 Commands", "open_palette").SetID("commands").Plain().HoverBG("#204254"),
		).Height(1).Gap(2).BG(deck),
		workspace(),
		lugo.Text("").SetID("status").Bind("status").Height(1).Wrap(false).FG(muted),
		lugo.Tooltip("command-hint", "commands", "Search local actions"),
	).SetID("harbor")
}

func workspace() *lugo.Node {
	logPane := lugo.Panel("01 / Field log",
		lugo.RichView(lugo.StyledDocument{}).SetID("report").Grow(1).
			SoftWrap(true).StickyBottom(true).ShowScrollbar(true),
		feedStatus(-1, "No report yet | F4 Replay"),
	).SetID("report-pane").BorderStyle("rounded")
	revisionPane := lugo.Panel("02 / Signals",
		lugo.Select("revision_kind",
			lugo.ChoiceOption{Value: "diff", Label: "Revision diff"},
			lugo.ChoiceOption{Value: "source", Label: "Buoy source"},
		).SetID("revision-kind").OnChange("show_revision"),
		lugo.DiffView(buoyDiff).SetID("signals-diff").DiffMode("auto").Grow(1),
		lugo.CodeBlock(buoySource, "lua").SetID("signals-code").ShowLineNumbers(true).
			HighlightLines(2).SoftWrap(true).Grow(1).Hidden(true),
	).BorderStyle("rounded")

	confirm := lugo.ConfirmDialog("terminal-confirm", "Terminal check", "Run the local child and return to this log?",
		"run_terminal", "close_confirm").Backdrop("scrim").CloseOnBackdrop(true).ZIndex(1).
		MaxWidth(50).Left(4).Top(3)
	handoff := lugo.Dialog("handoff", "Watch handoff", lugo.Column(
		lugo.Text("Pier 07 · Incoming watch"),
		lugo.Text("The terminal check runs a fixed local child. No network or files are needed.").FG(muted),
		confirm.Hidden(true),
	), lugo.Button("Return").DialogCancel(),
		lugo.Button("Terminal check", "open_confirm").SetID("handoff-check").AutoFocus(),
	).CloseOnBackdrop(true).OnClose("close_handoff").MaxWidth(60).Left(2).Top(2).Hidden(true)

	return lugo.Column(
		lugo.Split(logPane, revisionPane).SetID("deck-split").Ratio(0.55).MinSize(14).Grow(1),
		lugo.Textarea("draft", "Log a pier note…").SetID("draft").AutoFocus().WordWrap(true).
			SubmitOnEnter(true).OnSubmit("log_note").AutoHeight(true).MinHeight(1).MaxHeight(3).
			CharLimit(160).Prop("cursor_mode", "static").CursorStyle(lugo.CursorBar).BG(deck),
		lugo.CommandPalette("palette", harborKeys[1:]...).OnClose("close_palette").CloseOnBackdrop(true).Hidden(true),
		handoff,
		lugo.ToastHost().SetID("notices"),
	).SetID("workspace").Grow(1)
}

const buoySource = `local signals = {
  channel = 16,
  interval_s = 30,
  call_sign = "PIER-07",
}
return signals
`

const buoyDiff = `--- a/buoy.lua
+++ b/buoy.lua
@@ -1,6 +1,6 @@
 local signals = {
-  channel = 12,
+  channel = 16,
-  interval_s = 60,
+  interval_s = 30,
   call_sign = "PIER-07",
 }
 return signals
`
