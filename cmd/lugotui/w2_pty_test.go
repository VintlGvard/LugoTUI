//go:build linux || darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func TestW2HelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	mode := os.Getenv("W2_PTY_MODE")
	outFile := os.Getenv("W2_PTY_OUT_FILE")

	switch mode {
	case "paste":
		var mu sync.Mutex
		var val string
		p := tui.NewProgram(
			tui.WithView(tui.Column(
				tui.Text("READY_PASTE").SetID("banner"),
				tui.Input("").SetID("inp"),
			).SetID("root")),
			tui.WithOnReady(func(rt *tui.Runtime) {
				_ = rt.SetFocus("inp")
			}),
			tui.WithRendererFunc(func(screen tcell.Screen, rt *tui.Runtime, diagnostic string) {
				rt.Draw(screen, diagnostic)
				mu.Lock()
				val = rt.State("inp").Value
				mu.Unlock()
			}),
		)
		if err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "run failed: %v\n", err)
			os.Exit(2)
		}
		mu.Lock()
		final := val
		mu.Unlock()
		if err := os.WriteFile(outFile, []byte(final), 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "write failed: %v\n", err)
			os.Exit(3)
		}
		os.Exit(0)

	case "lifecycle":
		markerFile := os.Getenv("W2_SUSPEND_MARKER")
		resumeFD, err := strconv.Atoi(os.Getenv("W2_RESUME_FD"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "bad resume fd: %v\n", err)
			os.Exit(2)
		}
		resumePipe := os.NewFile(uintptr(resumeFD), "resume")

		var mu sync.Mutex
		lastW, lastH := 0, 0
		var prog *tui.Program
		prog = tui.NewProgram(
			tui.WithViewFunc(func(rt *tui.Runtime) *tui.Node {
				return tui.Column(
					tui.Textf("READY_LIFE|%s|%s|POST=%s", rt.String("exec", "WAIT"), rt.String("susp", "WAIT"), rt.String("post", "")).SetID("status"),
					tui.Button("OK", "clicked").SetID("btn"),
					tui.Text(rt.String("click")).SetID("click"),
					tui.Text(rt.String("blur")).SetID("blur"),
					tui.Text(rt.String("focus")).SetID("focus"),
				).SetID("root").Key("e", "do_exec").Key("s", "do_suspend").Key("z", "do_post")
			}),
			tui.WithOnFocus(func(rt *tui.Runtime, focused bool) error {
				if !focused {
					return rt.Set("blur", "WINDOW_LOST")
				}
				if rt.String("blur") != "" {
					return rt.Set("focus", "WINDOW_BACK")
				}
				return nil
			}),
			tui.WithAction("clicked", func(rt *tui.Runtime, _ any) error {
				return rt.Set("click", "CLICK_OK")
			}),
			tui.WithAction("do_exec", func(rt *tui.Runtime, _ any) error {
				go func() {
					doneCh := make(chan error, 1)
					cmd := exec.Command("/bin/sh", "-c", "printf 'CHILD_DONE'")
					err := prog.Exec(cmd, func(e error) {
						doneCh <- e
					})
					if err != nil {
						_ = prog.Set("exec", "ERR:"+err.Error())
						return
					}
					if de := <-doneCh; de != nil {
						_ = prog.Set("exec", "DONE_ERR:"+de.Error())
						return
					}
					_ = prog.Set("exec", "EXEC_OK")
				}()
				return nil
			}),
			tui.WithAction("do_suspend", func(rt *tui.Runtime, _ any) error {
				go func() {
					err := prog.Suspend(func() error {
						if wErr := os.WriteFile(markerFile, []byte("suspended"), 0o600); wErr != nil {
							return wErr
						}
						buf := make([]byte, 1)
						_, rErr := resumePipe.Read(buf)
						return rErr
					})
					if err != nil {
						_ = prog.Set("susp", "ERR:"+err.Error())
						return
					}
					_ = prog.Set("susp", "SUSP_OK")
				}()
				return nil
			}),
			tui.WithAction("do_post", func(rt *tui.Runtime, _ any) error {
				return rt.Set("post", "Z_OK")
			}),
			tui.WithRendererFunc(func(screen tcell.Screen, rt *tui.Runtime, diagnostic string) {
				rt.Draw(screen, diagnostic)
				w, h := screen.Size()
				mu.Lock()
				lastW, lastH = w, h
				mu.Unlock()
			}),
		)
		if err := prog.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "run failed: %v\n", err)
			os.Exit(2)
		}
		mu.Lock()
		res := fmt.Sprintf("SZ=%dx%d", lastW, lastH)
		mu.Unlock()
		if err := os.WriteFile(outFile, []byte(res), 0o600); err != nil {
			fmt.Fprintf(os.Stderr, "write failed: %v\n", err)
			os.Exit(3)
		}
		os.Exit(0)
	}
}

func TestW2RealPTYPasteExecSuspendAndRestore(t *testing.T) {
	testBin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	t.Run("input_and_bracketed_paste", func(t *testing.T) {
		outFile := filepath.Join(t.TempDir(), "paste.txt")
		script := `
import errno, fcntl, os, pty, selectors, struct, subprocess, sys, termios, time

test_bin, out_file = sys.argv[1], sys.argv[2]
master, slave = pty.openpty()
fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 24, 80, 0, 0))
if sys.platform == "darwin":
    fcntl.ioctl(slave, termios.FIONREAD, bytearray(4))
before = termios.tcgetattr(slave)

env = {k: v for k, v in os.environ.items() if k not in ("TMUX", "TERM_PROGRAM", "KITTY_WINDOW_ID", "WT_SESSION")}
env["TERM"] = "xterm-256color"
env["GO_WANT_HELPER_PROCESS"] = "1"
env["W2_PTY_MODE"] = "paste"
env["W2_PTY_OUT_FILE"] = out_file

def child_setup():
    os.setsid()
    fcntl.ioctl(0, termios.TIOCSCTTY, 0)

proc = subprocess.Popen(
    [test_bin, "-test.run=^TestW2HelperProcess$"],
    stdin=slave, stdout=slave, stderr=slave,
    preexec_fn=child_setup, env=env,
)
observed = bytearray()
sel = selectors.DefaultSelector()
sel.register(master, selectors.EVENT_READ)

def read_until(needle, timeout=5.0):
    end = time.monotonic() + timeout
    while needle not in observed and time.monotonic() < end:
        if sel.select(0.05):
            try:
                observed.extend(os.read(master, 65536))
            except OSError as e:
                if e.errno != errno.EIO:
                    raise
                return False
    return needle in observed

if not read_until(b"READY_PASTE") or not read_until(b"\x1b[?2004h"):
    proc.kill()
    raise RuntimeError(f"missing startup/paste enable: {observed[-512:]!r}")

os.write(master, b"hi ")
if not read_until(b"\x1b[2;4H"):
    proc.kill()
    raise RuntimeError(f"typed input cursor advance not rendered: {observed[-512:]!r}")

os.write(master, b"\x1b[200~\xf0\x9f\x8c\x8d \xd0\xbc\xd0\xb8\xd1\x80\x1b[201~")
if not read_until(b"\xd1\x80"):
    proc.kill()
    raise RuntimeError(f"bracketed paste not rendered: {observed[-512:]!r}")

os.write(master, b"\x11")
drain_end = time.monotonic() + 3.0
while proc.poll() is None and time.monotonic() < drain_end:
    if sel.select(0.05):
        try:
            observed.extend(os.read(master, 65536))
        except OSError:
            break
code = proc.wait(timeout=2)
if sys.platform == "darwin":
    fcntl.ioctl(slave, termios.FIONREAD, bytearray(4))
after = termios.tcgetattr(slave)
sel.close()
os.close(master)
os.close(slave)

if code != 0:
    raise RuntimeError(f"exit {code}: {observed[-512:]!r}")
if after != before:
    raise RuntimeError("termios not restored after paste test")
if b"\x1b[?2004l" not in observed:
    raise RuntimeError(f"expected bracketed paste disabled on exit: {observed[-512:]!r}")
if b"\x1b[?1004l" not in observed:
    raise RuntimeError(f"expected focus reporting disabled on exit: {observed[-512:]!r}")
`
		cmd := exec.Command("python3", "-c", script, testBin, outFile)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("PTY paste failed: %v\n%s", err, out)
		}
		got, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "hi 🌍 мир" {
			t.Fatalf("expected input value %q, got %q", "hi 🌍 мир", string(got))
		}
	})

	t.Run("exec_suspend_resize_and_restore", func(t *testing.T) {
		tmp := t.TempDir()
		outFile := filepath.Join(tmp, "life.txt")
		markerFile := filepath.Join(tmp, "suspended.flag")
		script := `
import errno, fcntl, os, pty, selectors, struct, subprocess, sys, termios, time

test_bin, out_file, marker_file = sys.argv[1], sys.argv[2], sys.argv[3]
master, slave = pty.openpty()
r_pipe, w_pipe = os.pipe()
fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 24, 80, 0, 0))
if sys.platform == "darwin":
    fcntl.ioctl(slave, termios.FIONREAD, bytearray(4))
before = termios.tcgetattr(slave)

env = {k: v for k, v in os.environ.items() if k not in ("TMUX", "TERM_PROGRAM", "KITTY_WINDOW_ID", "WT_SESSION")}
env["TERM"] = "xterm-256color"
env["GO_WANT_HELPER_PROCESS"] = "1"
env["W2_PTY_MODE"] = "lifecycle"
env["W2_PTY_OUT_FILE"] = out_file
env["W2_SUSPEND_MARKER"] = marker_file
env["W2_RESUME_FD"] = str(r_pipe)

def child_setup():
    os.setsid()
    fcntl.ioctl(0, termios.TIOCSCTTY, 0)

proc = subprocess.Popen(
    [test_bin, "-test.run=^TestW2HelperProcess$"],
    stdin=slave, stdout=slave, stderr=slave,
    pass_fds=(r_pipe,), preexec_fn=child_setup, env=env,
)
os.close(r_pipe)
observed = bytearray()
sel = selectors.DefaultSelector()
sel.register(master, selectors.EVENT_READ)

def read_until(needle, timeout=5.0):
    end = time.monotonic() + timeout
    while needle not in observed and time.monotonic() < end:
        if sel.select(0.05):
            try:
                observed.extend(os.read(master, 65536))
            except OSError as e:
                if e.errno != errno.EIO:
                    raise
                return False
    return needle in observed

if not read_until(b"READY_LIFE"):
    proc.kill()
    os.close(w_pipe)
    raise RuntimeError(f"missing READY_LIFE: {observed[-512:]!r}")

for event, expected in [(b"\x1b[O", b"WINDOW_LOST"), (b"\x1b[I", b"WINDOW_BACK"),
                        (b"\x1b[<0;3;2M\x1b[<0;3;2m", b"CLICK_OK")]:
    os.write(master, event)
    if not read_until(expected):
        proc.kill()
        os.close(w_pipe)
        raise RuntimeError(f"missing {expected!r}: {observed[-512:]!r}")

os.write(master, b"e")
if not read_until(b"CHILD_DONE") or not read_until(b"EXEC_OK"):
    proc.kill()
    os.close(w_pipe)
    raise RuntimeError(f"exec child output or EXEC_OK missing: {observed[-512:]!r}")

os.write(master, b"s")
end = time.monotonic() + 5.0
while not os.path.exists(marker_file) and time.monotonic() < end:
    if sel.select(0.02):
        try:
            observed.extend(os.read(master, 65536))
        except OSError:
            break
if not os.path.exists(marker_file):
    proc.kill()
    os.close(w_pipe)
    raise RuntimeError("suspend marker never appeared")

fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 30, 90, 0, 0))
os.write(w_pipe, b"1")
os.close(w_pipe)

if not read_until(b"SUSP_OK"):
    proc.kill()
    raise RuntimeError(f"SUSP_OK missing after resume: {observed[-512:]!r}")

os.write(master, b"z")
if not read_until(b"Z_OK"):
    proc.kill()
    raise RuntimeError(f"post-resume key Z_OK missing: {observed[-512:]!r}")

os.write(master, b"\x11")
drain_end = time.monotonic() + 3.0
while proc.poll() is None and time.monotonic() < drain_end:
    if sel.select(0.05):
        try:
            observed.extend(os.read(master, 65536))
        except OSError:
            break
code = proc.wait(timeout=2)
if sys.platform == "darwin":
    fcntl.ioctl(slave, termios.FIONREAD, bytearray(4))
after = termios.tcgetattr(slave)
sel.close()
os.close(master)
os.close(slave)

if code != 0:
    raise RuntimeError(f"exit {code}: {observed[-512:]!r}")
if after != before:
    raise RuntimeError("termios not restored after exec/suspend test")
if not (after[3] & termios.ICANON) or not (after[3] & termios.ECHO):
    raise RuntimeError("expected ICANON and ECHO restored")
if b"\x1b[?1004l" not in observed:
    raise RuntimeError(f"expected focus reporting disabled on exit: {observed[-512:]!r}")
`
		cmd := exec.Command("python3", "-c", script, testBin, outFile, markerFile)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("PTY lifecycle failed: %v\n%s", err, out)
		}
		got, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(string(got)) != "SZ=90x30" {
			t.Fatalf("expected resized screen size SZ=90x30, got %q", string(got))
		}
	})
}
