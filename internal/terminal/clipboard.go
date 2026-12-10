package terminal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/gdamore/tcell/v2"
)

const DefaultClipboardTimeout = 500 * time.Millisecond

var (
	ErrClipboardSandboxDisabled = errors.New("clipboard external process disabled in sandbox")
	ErrClipboardUnavailable     = errors.New("clipboard backend unavailable")
	ErrClipboardOversize        = errors.New("clipboard text exceeds size limit")
)

type ContextClipboard interface {
	Clipboard
	ReadContext(ctx context.Context) (string, error)
	WriteContext(ctx context.Context, text string) error
}

type SystemClipboardOptions struct {
	Timeout   time.Duration
	MaxBytes  int
	Sandboxed *bool
	GOOS      string
	LookupEnv func(string) (string, bool)
	LookPath  func(string) (string, error)
	RunCmd    func(ctx context.Context, name string, args []string, stdin string, isWrite bool, maxBytes int) (string, error)
}

type clipboardBackend struct {
	name      string
	readCmd   string
	readArgs  []string
	writeCmd  string
	writeArgs []string
}

type SystemClipboard struct {
	timeout   time.Duration
	maxBytes  int
	sandboxed *bool
	goos      string
	lookupEnv func(string) (string, bool)
	lookPath  func(string) (string, error)
	runCmd    func(ctx context.Context, name string, args []string, stdin string, isWrite bool, maxBytes int) (string, error)
}

func NewSystemClipboard() *SystemClipboard {
	return NewSystemClipboardWithOptions(SystemClipboardOptions{})
}

func NewSystemClipboardWithOptions(opts SystemClipboardOptions) *SystemClipboard {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultClipboardTimeout
	}
	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = core.MaxText
	}
	goos := opts.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	lookupEnv := opts.LookupEnv
	if lookupEnv == nil {
		lookupEnv = os.LookupEnv
	}
	lookPath := opts.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	runCmd := opts.RunCmd
	if runCmd == nil {
		runCmd = runClipboardCommand
	}
	return &SystemClipboard{
		timeout:   timeout,
		maxBytes:  maxBytes,
		sandboxed: opts.Sandboxed,
		goos:      goos,
		lookupEnv: lookupEnv,
		lookPath:  lookPath,
		runCmd:    runCmd,
	}
}

func (c *SystemClipboard) isSandboxed() bool {
	if c == nil {
		return false
	}
	if c.sandboxed != nil {
		return *c.sandboxed
	}
	return lookupEnvStr(c.lookupEnv, "LUGOTUI_SANDBOXED") == "1"
}

func (c *SystemClipboard) resolveBackend() (clipboardBackend, error) {
	if c == nil {
		return clipboardBackend{}, ErrClipboardUnavailable
	}
	if c.isSandboxed() {
		return clipboardBackend{}, ErrClipboardSandboxDisabled
	}
	switch c.goos {
	case "linux", "freebsd", "openbsd", "netbsd":
		if lookupEnvStr(c.lookupEnv, "WAYLAND_DISPLAY") != "" {
			if cp, err1 := c.lookPath("wl-copy"); err1 == nil {
				if ps, err2 := c.lookPath("wl-paste"); err2 == nil {
					return clipboardBackend{
						name:     "wl-clipboard",
						writeCmd: cp,
						readCmd:  ps,
						readArgs: []string{"--no-newline"},
					}, nil
				}
			}
		}
		if lookupEnvStr(c.lookupEnv, "DISPLAY") != "" {
			if xc, err := c.lookPath("xclip"); err == nil {
				return clipboardBackend{
					name:      "xclip",
					writeCmd:  xc,
					writeArgs: []string{"-selection", "clipboard"},
					readCmd:   xc,
					readArgs:  []string{"-selection", "clipboard", "-o"},
				}, nil
			}
			if xs, err := c.lookPath("xsel"); err == nil {
				return clipboardBackend{
					name:      "xsel",
					writeCmd:  xs,
					writeArgs: []string{"--clipboard", "--input"},
					readCmd:   xs,
					readArgs:  []string{"--clipboard", "--output"},
				}, nil
			}
		}
	case "darwin":
		if cp, err1 := c.lookPath("pbcopy"); err1 == nil {
			if ps, err2 := c.lookPath("pbpaste"); err2 == nil {
				return clipboardBackend{
					name:     "pbcopy",
					writeCmd: cp,
					readCmd:  ps,
				}, nil
			}
		}
	case "windows":
		if pwsh, err := c.lookPath("powershell.exe"); err == nil {
			return clipboardBackend{
				name:      "powershell",
				writeCmd:  pwsh,
				writeArgs: []string{"-NoProfile", "-NonInteractive", "-Command", "$v=[Console]::In.ReadToEnd();if($null -eq $v){$v=''};[Console]::InputEncoding=[System.Text.Encoding]::UTF8;Set-Clipboard -Value $v"},
				readCmd:   pwsh,
				readArgs:  []string{"-NoProfile", "-NonInteractive", "-Command", "[Console]::OutputEncoding=[System.Text.Encoding]::UTF8;Get-Clipboard -Raw"},
			}, nil
		}
		if clip, err := c.lookPath("clip.exe"); err == nil {
			return clipboardBackend{
				name:     "clip",
				writeCmd: clip,
			}, nil
		}
	}
	return clipboardBackend{}, ErrClipboardUnavailable
}

func (c *SystemClipboard) Backend() string {
	b, err := c.resolveBackend()
	if err != nil {
		return ""
	}
	return b.name
}

func (c *SystemClipboard) Available() bool {
	return c.Backend() != ""
}

func (c *SystemClipboard) Read() (string, error) {
	return c.ReadContext(context.Background())
}

func (c *SystemClipboard) ReadContext(ctx context.Context) (string, error) {
	b, err := c.resolveBackend()
	if err != nil {
		return "", err
	}
	if b.readCmd == "" {
		return "", fmt.Errorf("%s: %w", b.name, ErrClipboardUnavailable)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	text, err := c.runCmd(runCtx, b.readCmd, b.readArgs, "", false, c.maxBytes)
	if err != nil {
		return "", sanitizeClipboardError(b.name, err)
	}
	if len(text) > c.maxBytes {
		return "", fmt.Errorf("%s: %w", b.name, ErrClipboardOversize)
	}
	return text, nil
}

func (c *SystemClipboard) Write(text string) error {
	return c.WriteContext(context.Background(), text)
}

func (c *SystemClipboard) WriteContext(ctx context.Context, text string) error {
	if c == nil {
		return ErrClipboardUnavailable
	}
	if len(text) > c.maxBytes {
		return fmt.Errorf("clipboard: %w", ErrClipboardOversize)
	}
	b, err := c.resolveBackend()
	if err != nil {
		return err
	}
	if b.writeCmd == "" {
		return fmt.Errorf("%s: %w", b.name, ErrClipboardUnavailable)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, err = c.runCmd(runCtx, b.writeCmd, b.writeArgs, text, true, c.maxBytes)
	if err != nil {
		return sanitizeClipboardError(b.name, err)
	}
	return nil
}

func sanitizeClipboardError(backend string, err error) error {
	if errors.Is(err, ErrClipboardOversize) {
		return fmt.Errorf("%s: %w", backend, ErrClipboardOversize)
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return fmt.Errorf("%s: %w", backend, err)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return fmt.Errorf("%s: exit status %d", backend, exitErr.ExitCode())
	}
	return fmt.Errorf("%s: clipboard command failed", backend)
}

func runClipboardCommand(ctx context.Context, name string, args []string, stdin string, isWrite bool, maxBytes int) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 100 * time.Millisecond
	if isWrite {
		cmd.Stdin = strings.NewReader(stdin)
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		if err := cmd.Run(); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return "", ctxErr
			}
			return "", err
		}
		return "", nil
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return "", err
	}
	limit := int64(maxBytes)
	if limit <= 0 {
		limit = core.MaxText
	}
	data, readErr := io.ReadAll(io.LimitReader(stdout, limit+1))
	waitErr := cmd.Wait()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if readErr != nil {
		return "", readErr
	}
	if int64(len(data)) > limit {
		return "", ErrClipboardOversize
	}
	if waitErr != nil {
		return "", waitErr
	}
	return string(data), nil
}

type CompositeWritePolicy int

const (
	WritePrimaryThenFallback CompositeWritePolicy = iota
	WriteBoth
	WritePrimaryOnly
)

type CompositeClipboardOptions struct {
	Primary          Clipboard
	Fallback         Clipboard
	WritePolicy      CompositeWritePolicy
	Screen           tcell.Screen
	AllowScreenOSC52 bool
}

type CompositeClipboard struct {
	primary          Clipboard
	fallback         Clipboard
	writePolicy      CompositeWritePolicy
	screen           tcell.Screen
	allowScreenOSC52 bool
}

func NewCompositeClipboard(opts CompositeClipboardOptions) *CompositeClipboard {
	return &CompositeClipboard{
		primary:          opts.Primary,
		fallback:         opts.Fallback,
		writePolicy:      opts.WritePolicy,
		screen:           opts.Screen,
		allowScreenOSC52: opts.AllowScreenOSC52,
	}
}

func readClipboardWithContext(ctx context.Context, c Clipboard) (string, error) {
	if c == nil {
		return "", ErrClipboardUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if cc, ok := c.(ContextClipboard); ok {
		return cc.ReadContext(ctx)
	}
	return c.Read()
}

func writeClipboardWithContext(ctx context.Context, c Clipboard, text string) error {
	if c == nil {
		return ErrClipboardUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if cc, ok := c.(ContextClipboard); ok {
		return cc.WriteContext(ctx, text)
	}
	return c.Write(text)
}

func (c *CompositeClipboard) Read() (string, error) {
	return c.ReadContext(context.Background())
}

func (c *CompositeClipboard) ReadContext(ctx context.Context) (string, error) {
	if c == nil {
		return "", ErrClipboardUnavailable
	}
	var primaryErr error
	if c.primary != nil {
		text, err := readClipboardWithContext(ctx, c.primary)
		if err == nil {
			return text, nil
		}
		primaryErr = err
	}
	if ctx != nil && ctx.Err() != nil {
		return "", ctx.Err()
	}
	if c.fallback != nil {
		return readClipboardWithContext(ctx, c.fallback)
	}
	if primaryErr != nil {
		return "", primaryErr
	}
	return "", ErrClipboardUnavailable
}

func (c *CompositeClipboard) Write(text string) error {
	return c.WriteContext(context.Background(), text)
}

func (c *CompositeClipboard) WriteContext(ctx context.Context, text string) error {
	if c == nil {
		return ErrClipboardUnavailable
	}
	if len(text) > core.MaxText {
		return fmt.Errorf("clipboard: %w", ErrClipboardOversize)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	var wrote bool
	var primaryErr, fallbackErr error

	switch c.writePolicy {
	case WriteBoth:
		if c.primary != nil {
			if err := writeClipboardWithContext(ctx, c.primary, text); err == nil {
				wrote = true
			} else {
				primaryErr = err
			}
		}
		if c.fallback != nil && ctx.Err() == nil {
			if err := writeClipboardWithContext(ctx, c.fallback, text); err == nil {
				wrote = true
			} else {
				fallbackErr = err
			}
		}
	case WritePrimaryOnly:
		if c.primary != nil {
			if err := writeClipboardWithContext(ctx, c.primary, text); err == nil {
				wrote = true
			} else {
				primaryErr = err
			}
		}
	default:
		if c.primary != nil {
			if err := writeClipboardWithContext(ctx, c.primary, text); err == nil {
				wrote = true
			} else {
				primaryErr = err
			}
		}
		if !wrote && c.fallback != nil && ctx.Err() == nil {
			if err := writeClipboardWithContext(ctx, c.fallback, text); err == nil {
				wrote = true
			} else {
				fallbackErr = err
			}
		}
	}

	if c.allowScreenOSC52 && c.screen != nil && DetectCapabilities(c.screen).OSC52 && ctx.Err() == nil {
		c.screen.SetClipboard([]byte(text))
		wrote = true
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if wrote {
		return nil
	}
	if primaryErr != nil {
		return primaryErr
	}
	if fallbackErr != nil {
		return fallbackErr
	}
	return ErrClipboardUnavailable
}
