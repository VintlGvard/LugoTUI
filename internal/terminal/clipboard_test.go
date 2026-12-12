package terminal

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestSystemClipboardBackendSelectionAndOperations(t *testing.T) {
	tests := []struct {
		name        string
		goos        string
		env         map[string]string
		bins        map[string]bool
		wantBackend string
		wantWrite   string
		wantRead    string
	}{
		{
			name:        "wayland",
			goos:        "linux",
			env:         map[string]string{"WAYLAND_DISPLAY": "wayland-0"},
			bins:        map[string]bool{"wl-copy": true, "wl-paste": true},
			wantBackend: "wl-clipboard",
			wantWrite:   "/usr/bin/wl-copy",
			wantRead:    "/usr/bin/wl-paste --no-newline",
		},
		{
			name:        "x11_xclip",
			goos:        "linux",
			env:         map[string]string{"DISPLAY": ":0"},
			bins:        map[string]bool{"xclip": true, "xsel": true},
			wantBackend: "xclip",
			wantWrite:   "/usr/bin/xclip -selection clipboard",
			wantRead:    "/usr/bin/xclip -selection clipboard -o",
		},
		{
			name:        "x11_xsel_fallback",
			goos:        "linux",
			env:         map[string]string{"DISPLAY": ":0"},
			bins:        map[string]bool{"xsel": true},
			wantBackend: "xsel",
			wantWrite:   "/usr/bin/xsel --clipboard --input",
			wantRead:    "/usr/bin/xsel --clipboard --output",
		},
		{
			name:        "darwin_pbcopy",
			goos:        "darwin",
			bins:        map[string]bool{"pbcopy": true, "pbpaste": true},
			wantBackend: "pbcopy",
			wantWrite:   "/usr/bin/pbcopy",
			wantRead:    "/usr/bin/pbpaste",
		},
		{
			name:        "windows_powershell",
			goos:        "windows",
			bins:        map[string]bool{"powershell.exe": true},
			wantBackend: "powershell",
			wantWrite:   "/usr/bin/powershell.exe",
			wantRead:    "/usr/bin/powershell.exe",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stored := "Привет\r\n🌍"
			var lastWrite, lastRead string
			cb := NewSystemClipboardWithOptions(SystemClipboardOptions{
				GOOS:      tc.goos,
				LookupEnv: envLookup(tc.env),
				LookPath: func(bin string) (string, error) {
					if tc.bins[bin] {
						return "/usr/bin/" + bin, nil
					}
					return "", exec.ErrNotFound
				},
				RunCmd: func(_ context.Context, name string, args []string, stdin string, isWrite bool, _ int) (string, error) {
					sig := strings.TrimSpace(name + " " + strings.Join(args, " "))
					if isWrite {
						lastWrite = sig
						stored = stdin
						return "", nil
					}
					lastRead = sig
					return stored, nil
				},
			})
			if cb.Backend() != tc.wantBackend || !cb.Available() {
				t.Fatalf("backend=%q available=%v, want %q", cb.Backend(), cb.Available(), tc.wantBackend)
			}
			payload := "hello\r\nмир 🌍"
			if err := cb.Write(payload); err != nil {
				t.Fatalf("Write failed: %v", err)
			}
			got, err := cb.Read()
			if err != nil || got != payload {
				t.Fatalf("Read=(%q, %v), want %q", got, err, payload)
			}
			if tc.goos != "windows" && (lastWrite != tc.wantWrite || lastRead != tc.wantRead) {
				t.Fatalf("unexpected commands write=%q read=%q", lastWrite, lastRead)
			}
		})
	}
}

func TestPowerShellClipboardUTF8Pipes(t *testing.T) {
	name := "pwsh"
	if runtime.GOOS == "windows" {
		name = "powershell.exe"
	}
	shell, err := exec.LookPath(name)
	if err != nil {
		t.Skipf("%s unavailable", name)
	}
	payload := "мир 🌍\r\n$literal 'end'"
	t.Setenv("LUGOTUI_CLIP_FIXTURE", payload)
	cb := NewSystemClipboardWithOptions(SystemClipboardOptions{
		GOOS:      "windows",
		LookPath:  func(string) (string, error) { return shell, nil },
		LookupEnv: envLookup(nil),
		Timeout:   10 * time.Second,
		RunCmd: func(ctx context.Context, exe string, args []string, stdin string, write bool, limit int) (string, error) {
			last := len(args) - 1
			if strings.Contains(args[last], payload) {
				t.Fatal("clipboard text in command line")
			}
			args[last] = `
[Console]::SetIn([IO.StreamReader]::new([Console]::OpenStandardInput(), [Text.Encoding]::ASCII))
function Set-Clipboard([string]$Value) { if ($Value -cne $env:LUGOTUI_CLIP_FIXTURE) { exit 11 }; $script:written = $true }
function Get-Clipboard([switch]$Raw) { if (!$Raw) { exit 12 }; $env:LUGOTUI_CLIP_FIXTURE }
` + args[last]
			if write {
				args[last] += `; if (!$script:written) { exit 13 }`
			}
			return runClipboardCommand(ctx, exe, args, stdin, write, limit)
		},
	})
	if err := cb.Write(payload); err != nil {
		t.Errorf("UTF-8 stdin: %v", err)
	}
	if got, err := cb.Read(); err != nil || got != payload {
		t.Errorf("raw UTF-8 stdout: %q, %v", got, err)
	}
}

func TestSystemClipboardSandboxUnavailableAndRealProcessLimits(t *testing.T) {
	cbSandbox := NewSystemClipboardWithOptions(SystemClipboardOptions{
		GOOS:      "linux",
		LookupEnv: envLookup(map[string]string{"LUGOTUI_SANDBOXED": "1", "DISPLAY": ":0"}),
		LookPath:  func(bin string) (string, error) { return "/usr/bin/" + bin, nil },
		RunCmd: func(_ context.Context, _ string, _ []string, _ string, _ bool, _ int) (string, error) {
			t.Fatal("sandboxed clipboard must never execute external process")
			return "", nil
		},
	})
	if _, err := cbSandbox.Read(); !errors.Is(err, ErrClipboardSandboxDisabled) {
		t.Fatalf("expected ErrClipboardSandboxDisabled on Read, got %v", err)
	}
	if err := cbSandbox.Write("secret-token"); !errors.Is(err, ErrClipboardSandboxDisabled) {
		t.Fatalf("expected ErrClipboardSandboxDisabled on Write, got %v", err)
	}

	cbMissing := NewSystemClipboardWithOptions(SystemClipboardOptions{
		GOOS:      "linux",
		LookupEnv: envLookup(nil),
		LookPath:  func(string) (string, error) { return "", exec.ErrNotFound },
	})
	if cbMissing.Available() {
		t.Fatal("expected unavailable clipboard")
	}
	if _, err := cbMissing.Read(); !errors.Is(err, ErrClipboardUnavailable) {
		t.Fatalf("expected ErrClipboardUnavailable, got %v", err)
	}

	secret := "TOP_SECRET_VALUE_DO_NOT_LEAK"
	cbErrLeak := NewSystemClipboardWithOptions(SystemClipboardOptions{
		GOOS:      "darwin",
		LookupEnv: envLookup(nil),
		LookPath:  func(bin string) (string, error) { return "/usr/bin/" + bin, nil },
		RunCmd: func(_ context.Context, _ string, _ []string, stdin string, _ bool, _ int) (string, error) {
			return "", errors.New("stderr leaked " + stdin)
		},
	})
	if err := cbErrLeak.Write(secret); err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("error leaked secret payload: %v", err)
	}
	cbTiny := NewSystemClipboardWithOptions(SystemClipboardOptions{
		GOOS:      "darwin",
		MaxBytes:  8,
		LookupEnv: envLookup(nil),
		LookPath:  func(bin string) (string, error) { return "/usr/bin/" + bin, nil },
		RunCmd: func(_ context.Context, _ string, _ []string, _ string, _ bool, _ int) (string, error) {
			return "123456789", nil
		},
	})
	if _, err := cbTiny.Read(); !errors.Is(err, ErrClipboardOversize) {
		t.Fatalf("expected ErrClipboardOversize on read, got %v", err)
	}
	if err := cbTiny.Write("123456789"); !errors.Is(err, ErrClipboardOversize) {
		t.Fatalf("expected ErrClipboardOversize on write, got %v", err)
	}

	if shPath, err := exec.LookPath("sh"); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
		defer cancel()
		start := time.Now()
		_, err := runClipboardCommand(ctx, shPath, []string{"-c", "sleep 5"}, "", false, 1024)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected DeadlineExceeded from real subprocess timeout, got %v", err)
		}
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Fatalf("timeout took too long: %v", elapsed)
		}

		out, err := runClipboardCommand(context.Background(), shPath, []string{"-c", "printf '123456789'"}, "", false, 4)
		if !errors.Is(err, ErrClipboardOversize) || out != "" {
			t.Fatalf("expected ErrClipboardOversize from real stdout bound, got (%q, %v)", out, err)
		}
		_ = filepath.Base(shPath)
	}
}

type stubClipboard struct {
	readVal   string
	readErr   error
	writeErr  error
	written   []string
	readCalls int
}

func (s *stubClipboard) Read() (string, error) {
	s.readCalls++
	return s.readVal, s.readErr
}

func (s *stubClipboard) Write(text string) error {
	s.written = append(s.written, text)
	return s.writeErr
}

type spyClipboardScreen struct {
	tcell.SimulationScreen
	osc []string
}

func (s *spyClipboardScreen) SetClipboard(data []byte) {
	s.osc = append(s.osc, string(data))
}

func TestClipboardReadLargerThanPipe(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("requires sh")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	exact, err := runClipboardCommand(ctx, sh, []string{"-c", "printf 1234"}, "", false, 4)
	if err != nil || exact != "1234" {
		t.Fatalf("read at limit: %q, %v", exact, err)
	}
	out, err := runClipboardCommand(ctx, sh, []string{"-c", "while printf '%4096s' x; do :; done"}, "", false, 64)
	if !errors.Is(err, ErrClipboardOversize) || out != "" {
		t.Fatalf("overflow should stop the writer and discard clipboard data, got %d bytes, %v", len(out), err)
	}
}

func TestCompositeClipboardFallbackAndOSC52Policy(t *testing.T) {
	primaryEmpty := &stubClipboard{readVal: ""}
	fallbackFilled := &stubClipboard{readVal: "stale-fallback"}
	ccEmpty := NewCompositeClipboard(CompositeClipboardOptions{
		Primary:  primaryEmpty,
		Fallback: fallbackFilled,
	})
	got, err := ccEmpty.Read()
	if err != nil || got != "" || fallbackFilled.readCalls != 0 {
		t.Fatalf("empty primary read must succeed without hitting fallback: got=(%q,%v) fbCalls=%d", got, err, fallbackFilled.readCalls)
	}

	primaryFail := &stubClipboard{readErr: ErrClipboardUnavailable, writeErr: ErrClipboardUnavailable}
	fallbackOK := &stubClipboard{readVal: "from-fallback"}
	scr := &spyClipboardScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
	_ = scr.Init()
	defer scr.Fini()

	ccFallback := NewCompositeClipboard(CompositeClipboardOptions{
		Primary:          primaryFail,
		Fallback:         fallbackOK,
		WritePolicy:      WritePrimaryThenFallback,
		Screen:           scr,
		AllowScreenOSC52: false,
	})
	got, err = ccFallback.Read()
	if err != nil || got != "from-fallback" {
		t.Fatalf("expected fallback read 'from-fallback', got (%q, %v)", got, err)
	}
	if err := ccFallback.Write("secret-write"); err != nil {
		t.Fatalf("expected WritePrimaryThenFallback to succeed via fallback: %v", err)
	}
	if len(scr.osc) != 0 || len(fallbackOK.written) != 1 || fallbackOK.written[0] != "secret-write" {
		t.Fatalf("unexpected write results: osc=%v fb=%v", scr.osc, fallbackOK.written)
	}

	pOK := &stubClipboard{}
	fOK := &stubClipboard{}
	ccBoth := NewCompositeClipboard(CompositeClipboardOptions{
		Primary:          pOK,
		Fallback:         fOK,
		WritePolicy:      WriteBoth,
		Screen:           scr,
		AllowScreenOSC52: true,
	})
	if err := ccBoth.Write("both-payload"); err != nil {
		t.Fatalf("WriteBoth failed: %v", err)
	}
	if len(pOK.written) != 1 || len(fOK.written) != 1 || len(scr.osc) != 1 || scr.osc[0] != "both-payload" {
		t.Fatalf("WriteBoth + AllowScreenOSC52 mismatch: p=%v f=%v osc=%v", pOK.written, fOK.written, scr.osc)
	}

	if _, err := ccBoth.Read(); err != nil {
		t.Fatal(err)
	}
	if len(scr.osc) != 1 {
		t.Fatalf("Read must never emit OSC52 SetClipboard: %v", scr.osc)
	}

	ccPrimaryOnly := NewCompositeClipboard(CompositeClipboardOptions{
		Primary:     &stubClipboard{writeErr: ErrClipboardUnavailable},
		Fallback:    fOK,
		WritePolicy: WritePrimaryOnly,
	})
	if err := ccPrimaryOnly.Write("no-fallback"); !errors.Is(err, ErrClipboardUnavailable) {
		t.Fatalf("WritePrimaryOnly must fail when primary fails, got %v", err)
	}
}
