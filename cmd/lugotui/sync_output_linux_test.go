//go:build linux

package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSyncOutputRealLinuxPTY(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "lugotui")
	build := exec.Command("go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	script := `
import errno, fcntl, os, pty, selectors, struct, subprocess, sys, termios, time
from pathlib import Path
from tempfile import TemporaryDirectory

binary = sys.argv[1]
mode = sys.argv[2]

with TemporaryDirectory() as d:
    src = Path(d) / "app.lua"
    src.write_text('return {view=ui.text{id="s",text="pty-sync-1"}}\n', encoding="utf-8")
    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 24, 80, 0, 0))
    before = termios.tcgetattr(slave)
    env = {k: v for k, v in os.environ.items() if k not in ("TMUX", "TERM_PROGRAM", "KITTY_WINDOW_ID", "WT_SESSION")}
    env["TERM"] = "vt100"
    if mode == "wezterm":
        env["TERM_PROGRAM"] = "WezTerm"

    def child_setup():
        os.setsid()
        fcntl.ioctl(0, termios.TIOCSCTTY, 0)

    proc = subprocess.Popen([binary, "--app", str(src)], stdin=slave, stdout=slave, stderr=slave, preexec_fn=child_setup, env=env)
    observed = bytearray()
    sel = selectors.DefaultSelector()
    sel.register(master, selectors.EVENT_READ)
    deadline = time.monotonic() + 5.0
    while b"pty-sync-1" not in observed and time.monotonic() < deadline:
        if sel.select(0.1):
            try:
                observed.extend(os.read(master, 65536))
            except OSError as e:
                if e.errno != errno.EIO:
                    raise
                break
    os.write(master, b"\x11")
    drain_end = time.monotonic() + 2.0
    while proc.poll() is None and time.monotonic() < drain_end:
        if sel.select(0.05):
            try:
                observed.extend(os.read(master, 65536))
            except OSError:
                break
    code = proc.wait(timeout=2)
    after = termios.tcgetattr(slave)
    sel.close()
    os.close(master)
    os.close(slave)
    if code != 0:
        raise RuntimeError(f"exit {code}: {observed[-512:]!r}")
    if after != before:
        raise RuntimeError("termios not restored")
    has_begin = b"\x1b[?2026h" in observed
    has_end = b"\x1b[?2026l" in observed
    if mode == "wezterm" and not (has_begin and has_end):
        raise RuntimeError(f"expected DEC 2026 sequences in wezterm mode: {observed!r}")
    if mode == "vt100" and (has_begin or has_end):
        raise RuntimeError(f"unexpected DEC 2026 sequences in vt100 mode: {observed!r}")
`
	for _, mode := range []string{"wezterm", "vt100"} {
		t.Run(mode, func(t *testing.T) {
			cmd := exec.Command("python3", "-c", script, binary, mode)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("PTY %s failed: %v\n%s", mode, err, out)
			}
		})
	}
}
