package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	lugo "github.com/VintlGvard/LugoTUI"
)

func harborActions(program func() *lugo.Program, probe func() (*exec.Cmd, error)) map[string]lugo.ActionHandler {
	var replay reportReplay
	return map[string]lugo.ActionHandler{
		"log_note":      logNote,
		"show_revision": showRevision,
		"open_palette":  visibility("palette", true),
		"close_palette": visibility("palette", false),
		"open_handoff": func(rt *lugo.Runtime, _ any) error {
			if err := setVisible(rt, "palette", false); err != nil {
				return err
			}
			return setVisible(rt, "handoff", true)
		},
		"close_handoff": visibility("handoff", false),
		"open_confirm":  visibility("terminal-confirm", true),
		"close_confirm": visibility("terminal-confirm", false),
		"replay_report": replay.start,
		"report_chunk":  replay.advance,
		"run_terminal": func(rt *lugo.Runtime, _ any) error {
			if err := setVisible(rt, "terminal-confirm", false); err != nil {
				return err
			}
			if err := setVisible(rt, "handoff", false); err != nil {
				return err
			}
			if err := rt.Set("status", "Checking terminal…"); err != nil {
				return err
			}
			return rt.StageEffect(lugo.Effect{Name: "terminal", Action: "terminal_result", Work: func(ctx context.Context) (map[string]any, error) {
				status := "Terminal restored"
				if err := runTerminalProbe(ctx, program(), probe); err != nil {
					status = fmt.Sprintf("Terminal check failed; retry from Handoff (%v)", err)
				}
				return map[string]any{"status": status}, nil
			}})
		},
		"terminal_result": func(rt *lugo.Runtime, value any) error {
			event, _ := value.(map[string]any)
			status, ok := event["status"].(string)
			if !ok {
				return fmt.Errorf("terminal result must include status text")
			}
			return rt.Set("status", status)
		},
	}
}

func setVisible(rt *lugo.Runtime, id string, visible bool) error {
	return rt.Patch(id, map[string]any{"hidden": !visible})
}

func visibility(id string, visible bool) lugo.ActionHandler {
	return func(rt *lugo.Runtime, _ any) error { return setVisible(rt, id, visible) }
}

func showRevision(rt *lugo.Runtime, _ any) error {
	source := rt.String("revision_kind") == "source"
	if err := setVisible(rt, "signals-diff", !source); err != nil {
		return err
	}
	return setVisible(rt, "signals-code", source)
}

func logNote(rt *lugo.Runtime, _ any) error {
	note := strings.TrimSpace(rt.String("draft"))
	if note == "" {
		return rt.Set("status", "Enter a note first")
	}
	if err := rt.Set("latest_note", note); err != nil {
		return err
	}
	if err := rt.Set("draft", ""); err != nil {
		return err
	}
	firstLine, _, _ := strings.Cut(note, "\n")
	if err := rt.Set("status", "Latest: "+firstLine); err != nil {
		return err
	}
	if err := rt.AddInt("note_number", 1); err != nil {
		return err
	}
	id := fmt.Sprintf("note-%d", rt.Int("note_number"))
	return rt.Replace("notices", lugo.ToastHost(lugo.Toast(id, "Note logged", "success").TTL(2200)).SetID("notices"))
}

func runTerminalProbe(ctx context.Context, program *lugo.Program, probe func() (*exec.Cmd, error)) error {
	cmd, err := probe()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return program.ExecContext(ctx, cmd, nil)
}
