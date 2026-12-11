//go:build linux

package runner

import (
	"debug/elf"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gdamore/tcell/v2"
)

func newPlatformScreen() (tcell.Screen, error) {
	if os.Getenv("LUGOTUI_SANDBOXED") != "1" {
		return tcell.NewScreen()
	}
	tty, err := tcell.NewStdIoTty()
	if err != nil {
		return nil, fmt.Errorf("sandbox terminal: %w", err)
	}
	return tcell.NewTerminfoScreenFromTty(tty)
}

func isDynamicallyLinkedELF(path string) (bool, error) {
	f, err := elf.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	for _, p := range f.Progs {
		if p.Type == elf.PT_INTERP {
			return true, nil
		}
	}
	return false, nil
}

func runPlatformSandbox(options Options) error {
	if options.SocketPath != "" {
		return errors.New("sandbox socket transport is disabled; no host directories are exposed")
	}
	bwrap, err := exec.LookPath("bwrap")
	if err != nil {
		return errors.New("sandbox requires bubblewrap; refusing unisolated execution")
	}
	limit, err := exec.LookPath("prlimit")
	if err != nil {
		return errors.New("sandbox requires prlimit; refusing unisolated execution")
	}
	binary, err := os.Executable()
	if err != nil {
		return err
	}
	binary, err = filepath.EvalSymlinks(binary)
	if err != nil {
		return err
	}
	dyn, err := isDynamicallyLinkedELF(binary)
	if err != nil {
		return fmt.Errorf("sandbox failed to inspect executable: %w", err)
	}
	if dyn {
		return errors.New("sandbox requires a static binary (build with CGO_ENABLED=0); current executable is dynamically linked")
	}
	args := []string{
		"--as=4294967296", "--cpu=120", "--nofile=64", "--",
		bwrap, "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
		"--setenv", "TERM", os.Getenv("TERM"),
		"--setenv", "LANG", "C.UTF-8",
		"--setenv", "GOMEMLIMIT", "512MiB",
		"--setenv", "LUGOTUI_SANDBOXED", "1",
		"--tmpfs", "/", "--proc", "/proc", "--dev", "/dev",
		"--ro-bind", binary, "/app", "--chdir", "/",
	}
	if options.AppFile != "" {
		path, err := filepath.Abs(options.AppFile)
		if err != nil {
			return err
		}
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > 1<<20 {
			return errors.New("sandbox application must be regular file <= 1 MiB")
		}
		args = append(args, "--ro-bind", path, "/ui.lua")
	}
	args = append(args, "--", "/app")
	if options.AppFile != "" {
		args = append(args, "--app", "/ui.lua")
	}
	if options.HotReloadInterval != nil {
		args = append(args, "--hot-reload-interval", options.HotReloadInterval.String())
	}
	if options.Check {
		args = append(args, "--check")
	}
	if options.Snapshot {
		args = append(args, "--snapshot")
	}
	cmd := exec.Command(limit, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("sandbox execution failed (no fallback): %w", err)
	}
	return nil
}
