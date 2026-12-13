package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/assets"
	"github.com/VintlGvard/LugoTUI/internal/core"
	enginert "github.com/VintlGvard/LugoTUI/internal/runtime"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

const loopSource = `local ui=require('ui')
return {view=ui.text{id='text',text='before'}, keymap={F1='emit',['Ctrl+Q']='emit',['Ctrl+C']='emit',F5='emit'}, actions={
 emit=function() host.dispatch('start',{}) end,
 done=function() ui.patch('text',{text='after'}); host.dispatch('done',{}) end,
 change=function() ui.patch('text',{text='changed'}) end}}
`

type observedScreen struct {
	tcell.SimulationScreen
	shows     chan string
	finalized chan struct{}
}

func (s *observedScreen) Fini() {
	s.SimulationScreen.Fini()
	if s.finalized != nil {
		close(s.finalized)
	}
}

func (s *observedScreen) Show() {
	s.SimulationScreen.Show()
	cells, _, _ := s.GetContents()
	var text strings.Builder
	for _, cell := range cells {
		text.WriteString(string(cell.Runes))
	}
	s.shows <- text.String()
}
func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(3 * time.Second):
		t.Fatal("loop timed out")
		var zero T
		return zero
	}
}
func startLoop(t *testing.T, options Options, source func() (string, error)) (*observedScreen, <-chan error) {
	t.Helper()
	r, err := enginert.Load(loopSource)
	if err != nil {
		t.Fatal(err)
	}
	s := &observedScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), shows: make(chan string, 128)}
	if err = s.Init(); err != nil {
		t.Fatal(err)
	}
	if options.AppFile != "" {
		s.SetSize(160, 8)
	} else {
		s.SetSize(60, 8)
	}
	done := make(chan error, 1)
	go func() {
		if options.AppFile != "" {
			r.Close()
			options.Screen = s
			done <- RunOptions(options)
			return
		}
		done <- runScreen(options, s, r, source)
	}()
	receive(t, s.shows)
	t.Cleanup(func() {
		s.PostEventWait(tcell.NewEventKey(tcell.KeyExit, 0, 0))
		if err := receive(t, done); err != nil {
			t.Error(err)
		}
	})
	return s, done
}
func runScreen(options Options, screen tcell.Screen, r *enginert.Runtime, source func() (string, error)) error {
	var read func(luaSourceBatch) (string, error)
	if source != nil {
		read = func(luaSourceBatch) (string, error) { return source() }
	}
	return runScreenWithWatcher(options, screen, r, read, nil, nil)
}

func readSource(path string) (string, error) {
	return (luaSourceBatch{}).entry(Options{AppFile: path})
}

func testKeys() *ReservedKeys { return &ReservedKeys{Quit: []string{"Exit"}, Reload: []string{"F5"}} }

func TestAnimationRedrawOnlyOnFrameChange(t *testing.T) {
	r, err := enginert.Load(`local ui=require('ui'); return {view=ui.spinner{id='spinner',frames={'x','y'},interval=500}}`)
	if err != nil {
		t.Fatal(err)
	}
	s := &observedScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), shows: make(chan string, 128)}
	if err = s.Init(); err != nil {
		r.Close()
		t.Fatal(err)
	}
	s.SetSize(20, 2)
	done := make(chan error, 1)
	go func() { done <- runScreen(Options{ReservedKeys: testKeys()}, s, r, nil) }()
	t.Cleanup(func() {
		s.PostEventWait(tcell.NewEventKey(tcell.KeyExit, 0, 0))
		if err := receive(t, done); err != nil {
			t.Error(err)
		}
	})
	first := receive(t, s.shows)
	select {
	case <-s.shows:
		t.Fatal("unchanged animation requested redraw")
	case <-time.After(100 * time.Millisecond):
	}
	if next := receive(t, s.shows); next == first {
		t.Fatal("spinner frame did not change")
	}
}

func TestSocketRedrawAndEvents(t *testing.T) {
	dir, err := os.MkdirTemp(".", ".runner-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Remove(dir); err != nil {
			t.Error(err)
		}
	})
	path := dir + "/agent.sock"
	s, _ := startLoop(t, Options{SocketPath: path, ReservedKeys: testKeys()}, nil)
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	reader := bufio.NewReader(conn)
	request := func(data string) string {
		t.Helper()
		if _, err := conn.Write([]byte(data + "\n")); err != nil {
			t.Fatal(err)
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		return line
	}
	request(`{"method":"snapshot"}`)
	request(`{"method":"events"}`)
	if reply := request(`{"method":"inspect_metrics"}`); !strings.Contains(reply, `"code":"unknown_command"`) {
		t.Fatalf("default socket exposed debug metrics: %s", reply)
	}
	select {
	case <-s.shows:
		t.Fatal("read-only socket request redrew")
	default:
	}
	request(`{"method":"message","action":"change"}`)
	receive(t, s.shows)
	request(`{"method":"message","action":"emit"}`)
	if reply := request(`{"method":"events"}`); !strings.Contains(reply, `"action":"start"`) {
		t.Fatal(reply)
	}
	select {
	case <-s.shows:
		t.Fatal("unchanged frame after emit should skip Show")
	default:
	}
}

func TestDebugIPCSocketUsesExistingLoop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix-socket fixture")
	}
	dir, err := os.MkdirTemp(".", ".runner-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Remove(dir); err != nil {
			t.Error(err)
		}
	})
	path := filepath.Join(dir, "debug.sock")
	s, _ := startLoop(t, Options{SocketPath: path, IPCDebug: true, ReservedKeys: testKeys()}, nil)
	conn, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintln(conn, `{"method":"inspect_metrics"}`); err != nil {
		t.Fatal(err)
	}
	var reply struct {
		OK     bool
		Result struct {
			Version int `json:"protocol_version"`
			Frame   struct {
				Sequence  uint64
				NodeCount int
			}
		}
	}
	if err := json.NewDecoder(conn).Decode(&reply); err != nil || !reply.OK || reply.Result.Version != 1 || reply.Result.Frame.Sequence != 1 || reply.Result.Frame.NodeCount != 1 {
		t.Fatalf("debug reply: %+v, %v", reply, err)
	}
	select {
	case <-s.shows:
		t.Fatal("inspection caused a redraw")
	default:
	}
}

func TestDebugIPCRequiresLiveSocketOutsideSandbox(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--debug-ipc"}, "requires a live socket"},
		{[]string{"--debug-ipc", "--socket", "private-path.sock", "--check"}, "requires a live socket"},
		{[]string{"--debug-ipc", "--socket", "private-path.sock", "--sandbox"}, "unavailable in the process sandbox"},
	} {
		if err := RunCLI(tc.args, ""); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: expected %q, got %v", tc.args, tc.want, err)
		}
	}
	t.Setenv("LUGOTUI_SANDBOXED", "1")
	if err := RunCLI([]string{"--debug-ipc", "--socket", "private-path.sock"}, ""); !errors.Is(err, errDebugIPCSandbox) {
		t.Errorf("isolated process debug IPC: %v", err)
	}
}

func TestCallbackTaskAndReentrantError(t *testing.T) {
	seen := make(chan string, 8)
	callback := func(r *enginert.Runtime, event enginert.HostEvent) error {
		seen <- event.Action
		if event.Action == "start" {
			_, err := r.StartTask("done", func(context.Context) (map[string]any, error) { return map[string]any{}, nil })
			if err != nil {
				return err
			}
			r.Events = append(r.Events, enginert.HostEvent{Action: "nested"})
			return errors.New("callback failure")
		}
		return nil
	}
	s, _ := startLoop(t, Options{OnEvent: callback, ReservedKeys: testKeys()}, nil)
	s.PostEventWait(tcell.NewEventKey(tcell.KeyF1, 0, 0))
	got := map[string]bool{}
	for len(got) < 3 {
		got[receive(t, seen)] = true
	}
	if !got["start"] || !got["nested"] || !got["done"] {
		t.Fatal(got)
	}
	for {
		text := receive(t, s.shows)
		if strings.Contains(text, "after") && strings.Contains(text, "callback failure") {
			break
		}
	}
}

func TestManagedReloadPreservesRuntimeTheme(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	control := make(chan ControlMsg, 2)
	control <- ControlMsg{Kind: ControlReload}
	control <- ControlMsg{Kind: ControlQuit}
	var themes []core.Theme
	err := RunOptions(Options{
		Source:  loopSource,
		Screen:  s,
		Control: control,
		Theme:   core.NordTheme(),
		OnReady: func(r *enginert.Runtime) { r.Theme = core.DraculaTheme() },
		Renderer: enginert.RendererFunc(func(_ tcell.Screen, r *enginert.Runtime, _ string) {
			themes = append(themes, r.Theme)
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(themes) < 2 || themes[len(themes)-1] != core.DraculaTheme() {
		t.Fatalf("theme after managed reload: %+v", themes)
	}
}

func TestReloadCancelsTask(t *testing.T) {
	cancelled := make(chan struct{})
	started := make(chan struct{}, 1)
	completed := make(chan struct{}, 1)
	count := 0
	callback := func(r *enginert.Runtime, event enginert.HostEvent) error {
		if event.Action == "done" {
			completed <- struct{}{}
		}
		if event.Action == "start" {
			count++
			waitForCancellation := count == 1
			_, err := r.StartTask("done", func(ctx context.Context) (map[string]any, error) {
				if !waitForCancellation {
					return map[string]any{}, nil
				}
				<-ctx.Done()
				close(cancelled)
				return nil, ctx.Err()
			})
			started <- struct{}{}
			return err
		}
		return nil
	}
	s, _ := startLoop(t, Options{OnEvent: callback, ReservedKeys: testKeys()}, func() (string, error) { return loopSource, nil })
	s.PostEventWait(tcell.NewEventKey(tcell.KeyF1, 0, 0))
	receive(t, started)
	s.PostEventWait(tcell.NewEventKey(tcell.KeyF5, 0, 0))
	receive(t, cancelled)
	s.PostEventWait(tcell.NewEventKey(tcell.KeyF1, 0, 0))
	receive(t, started)
	receive(t, completed)
}

func TestTaskErrorDiagnostic(t *testing.T) {
	s, _ := startLoop(t, Options{ReservedKeys: testKeys(), OnEvent: func(r *enginert.Runtime, _ enginert.HostEvent) error {
		_, err := r.StartTask("done", func(context.Context) (map[string]any, error) { return nil, errors.New("worker failure") })
		return err
	}}, nil)
	s.PostEventWait(tcell.NewEventKey(tcell.KeyF1, 0, 0))
	for {
		if strings.Contains(receive(t, s.shows), "worker failure") {
			break
		}
	}
}

func TestFileWatcherAutoReload(t *testing.T) {
	dir := t.TempDir()
	appFile := filepath.Join(dir, "app.lua")
	v1 := "local ui=require('ui'); return {view=ui.text{id='t',text='version-one'}}"
	if err := os.WriteFile(appFile, []byte(v1), 0600); err != nil {
		t.Fatal(err)
	}
	s, _ := startLoop(t, Options{AppFile: appFile, ReservedKeys: testKeys()}, nil)
	v2 := "local ui=require('ui'); return {view=ui.text{id='t',text='version-two-updated'}}"
	if err := os.WriteFile(appFile, []byte(v2), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		if strings.Contains(receive(t, s.shows), "version-two-updated") {
			break
		}
	}
	if err := os.WriteFile(appFile, []byte("broken syntax !!!"), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		if strings.Contains(receive(t, s.shows), "parse error") {
			break
		}
	}
	v3 := "local ui=require('ui'); return {view=ui.text{id='t',text='version-three-fixed'}}"
	if err := os.WriteFile(appFile, []byte(v3), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		if strings.Contains(receive(t, s.shows), "version-three-fixed") {
			break
		}
	}
}

func TestFileWatcherReloadsChangesMadeDuringOnReady(t *testing.T) {
	dir := t.TempDir()
	appFile := filepath.Join(dir, "app.lua")
	v1 := "local ui=require('ui'); return {view=ui.text{id='t',text='version-one'}}"
	v2 := "local ui=require('ui'); return {view=ui.text{id='t',text='version-two-updated-from-ready'}}"
	if err := os.WriteFile(appFile, []byte(v1), 0600); err != nil {
		t.Fatal(err)
	}
	s := &observedScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), shows: make(chan string, 128)}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(60, 8)
	done := make(chan error, 1)
	go func() {
		done <- RunOptions(Options{
			AppFile:      appFile,
			Screen:       s,
			ReservedKeys: testKeys(),
			OnReady: func(*enginert.Runtime) {
				tmp := appFile + ".tmp"
				if err := os.WriteFile(tmp, []byte(v2), 0600); err != nil {
					t.Errorf("write tmp: %v", err)
					return
				}
				if err := os.Rename(tmp, appFile); err != nil {
					t.Errorf("rename tmp: %v", err)
				}
			},
		})
	}()
	defer func() {
		s.PostEventWait(tcell.NewEventKey(tcell.KeyExit, 0, 0))
		if err := receive(t, done); err != nil {
			t.Error(err)
		}
	}()

	deadline := time.After(1500 * time.Millisecond)
	for {
		select {
		case frame := <-s.shows:
			if strings.Contains(frame, "version-two-updated-from-ready") {
				return
			}
		case <-deadline:
			t.Fatal("file watcher missed update made before watcher started")
		}
	}
}

func TestReadSource(t *testing.T) {
	path := t.TempDir() + "/app.lua"
	for _, size := range []int{0, 1 << 20, 1<<20 + 1} {
		want := strings.Repeat("x", size)
		if err := os.WriteFile(path, []byte(want), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := readSource(path)
		if size > 1<<20 {
			if err == nil {
				t.Fatal("oversized source accepted")
			}
		} else if err != nil || got != want {
			t.Fatalf("size %d: length %d, error %v", size, len(got), err)
		}
	}
	if _, err := readSource(path + ".missing"); err == nil {
		t.Fatal("missing source accepted")
	}
	if got, err := readSource(""); err != nil || got != assets.DemoSource {
		t.Fatalf("embedded source: %v", err)
	}
}

func TestReservedKeys(t *testing.T) {
	if normalizeKey("Alt-Rune[-]") != "Alt+Rune[-]" || normalizeKey("Rune[-]") == normalizeKey("Rune[+]") {
		t.Fatal("rune punctuation normalized")
	}
	if _, err := reservedKeys(&ReservedKeys{Quit: []string{"Rune[-]", "Rune[+]"}}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name         string
		keys         *ReservedKeys
		quit, reload bool
	}{
		{"default", nil, true, true}, {"disabled", &ReservedKeys{}, false, false}, {"override", &ReservedKeys{Quit: []string{"Exit"}, Reload: []string{"F4"}}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bindings, err := reservedKeys(tc.keys)
			if err != nil {
				t.Fatal(err)
			}
			if (bindings["Ctrl+Q"] == "quit") != tc.quit || (bindings["F5"] == "reload") != tc.reload {
				t.Fatal(bindings)
			}
		})
	}
	for _, keys := range []*ReservedKeys{{Quit: []string{"bogus"}}, {Quit: []string{"Ctrl-Q", "Ctrl+Q"}}, {Quit: []string{"F5"}, Reload: []string{"F5"}}} {
		if _, err := reservedKeys(keys); err == nil {
			t.Fatal("invalid keys accepted", keys)
		}
	}
	for _, name := range []string{"Ctrl-Q", "Ctrl+Q", "Alt+Rune[x]", "Rune[x]", "Rune[-]", "F5"} {
		if !validKeyName(name) {
			t.Fatal(name)
		}
	}
}

func TestDisabledAndOverriddenKeysLoop(t *testing.T) {
	seen := make(chan string, 8)
	s, _ := startLoop(t, Options{ReservedKeys: &ReservedKeys{Quit: []string{"Exit"}}, OnEvent: func(_ *enginert.Runtime, event enginert.HostEvent) error { seen <- event.Action; return nil }}, nil)
	for _, key := range []tcell.Key{tcell.KeyCtrlQ, tcell.KeyCtrlC, tcell.KeyF5} {
		s.PostEventWait(tcell.NewEventKey(key, 0, 0))
		if receive(t, seen) != "start" {
			t.Fatal("key not forwarded")
		}
	}
}

func TestDefaultQuitLoop(t *testing.T) {
	for _, key := range []tcell.Key{tcell.KeyCtrlQ, tcell.KeyCtrlC} {
		r, err := enginert.Load(loopSource)
		if err != nil {
			t.Fatal(err)
		}
		s := &observedScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), shows: make(chan string, 8)}
		if err = s.Init(); err != nil {
			t.Fatal(err)
		}
		s.SetSize(60, 8)
		done := make(chan error, 1)
		go func() { done <- runScreen(Options{}, s, r, nil) }()
		receive(t, s.shows)
		s.PostEventWait(tcell.NewEventKey(key, 0, 0))
		if err := receive(t, done); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAutonomousAnimationStopsWhenInactive(t *testing.T) {
	source := `local ui=require('ui')
return {view=ui.spinner{id='spin',frames={'A','B'},interval=16},keymap={F1='stop'},
actions={stop=function() ui.patch('spin',{running=false}) end}}`
	r, err := enginert.Load(source)
	if err != nil {
		t.Fatal(err)
	}
	s := &observedScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), shows: make(chan string, 128)}
	if err = s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(20, 2)
	done := make(chan error, 1)
	go func() { done <- runScreen(Options{ReservedKeys: testKeys()}, s, r, nil) }()
	t.Cleanup(func() {
		s.PostEventWait(tcell.NewEventKey(tcell.KeyExit, 0, 0))
		if err := receive(t, done); err != nil {
			t.Error(err)
		}
	})
	initial := receive(t, s.shows)
	animationDeadline := time.NewTimer(time.Second)
	defer animationDeadline.Stop()
animated:
	for {
		select {
		case frame := <-s.shows:
			if frame != initial {
				break animated
			}
		case <-animationDeadline.C:
			t.Fatal("spinner did not animate without input")
		}
	}
	s.PostEventWait(tcell.NewEventKey(tcell.KeyF1, 0, 0))
	quiet := time.NewTimer(80 * time.Millisecond)
	defer quiet.Stop()
	deadline := time.NewTimer(time.Second)
	defer deadline.Stop()
	for {
		select {
		case <-s.shows:
			if !quiet.Stop() {
				select {
				case <-quiet.C:
				default:
				}
			}
			quiet.Reset(80 * time.Millisecond)
		case <-quiet.C:
			return
		case <-deadline.C:
			t.Fatal("inactive animation kept redrawing")
		}
	}
}

func TestLoopExitReleasesResources(t *testing.T) {
	for _, failSocket := range []bool{false, true} {
		t.Run(fmt.Sprint("socket-error=", failSocket), func(t *testing.T) {
			r, err := enginert.Load(loopSource)
			if err != nil {
				t.Fatal(err)
			}
			cancelled := make(chan struct{})
			if _, err := r.StartTask("done", func(ctx context.Context) (map[string]any, error) {
				<-ctx.Done()
				close(cancelled)
				return nil, ctx.Err()
			}); err != nil {
				t.Fatal(err)
			}
			s := &observedScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), shows: make(chan string, 8), finalized: make(chan struct{})}
			if err := s.Init(); err != nil {
				t.Fatal(err)
			}
			s.SetSize(60, 8)
			dir, err := os.MkdirTemp(".", ".lifecycle-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Remove(dir); err != nil {
					t.Error(err)
				}
			})
			path := filepath.Join(dir, "agent.sock")
			if failSocket {
				path = filepath.Join(dir, "missing", "agent.sock")
			}
			done := make(chan error, 1)
			go func() { done <- runScreen(Options{SocketPath: path}, s, r, nil) }()
			var conn net.Conn
			if !failSocket {
				receive(t, s.shows)
				conn, err = net.Dial("unix", path)
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				s.PostEventWait(tcell.NewEventKey(tcell.KeyCtrlQ, 0, 0))
			}
			if err := receive(t, done); (err != nil) != failSocket {
				t.Fatalf("exit error: %v", err)
			}
			receive(t, cancelled)
			receive(t, s.finalized)
			if !failSocket {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("socket remains: %v", err)
				}
				if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
					t.Fatal(err)
				}
				if _, err := conn.Read(make([]byte, 1)); err == nil {
					t.Fatal("socket connection remains open")
				} else if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
					t.Fatal("socket close timed out")
				}
			}
		})
	}
}

func TestSandboxFailsClosedWithoutDependencies(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux sandbox")
	}
	t.Setenv("PATH", t.TempDir())
	if err := Sandbox(Options{Check: true}); err == nil || !strings.Contains(err.Error(), "requires bubblewrap; refusing unisolated execution") {
		t.Fatal(err)
	}
	if err := Sandbox(Options{SocketPath: "agent.sock"}); err == nil || !strings.Contains(err.Error(), "socket transport is disabled") {
		t.Fatal(err)
	}
}

func TestSandboxRejectsHostOptions(t *testing.T) {
	for _, options := range []Options{
		{OnEvent: func(*enginert.Runtime, enginert.HostEvent) error { return nil }},
		{ReservedKeys: &ReservedKeys{}},
		{Theme: core.Theme{Foreground: "red"}},
		{Source: "return {view={type='text'}}"},
		{View: &widgets.Node{Type: "text", ID: "t"}},
		{InitialData: map[string]any{"k": "v"}},
		{Inline: true, InlineHeight: 5},
		{FPS: 30},
		{Control: make(chan ControlMsg)},
	} {
		if err := Sandbox(options); err == nil || !strings.Contains(err.Error(), "cannot serialize") {
			t.Fatal(err)
		}
	}
}

func TestDiagnosticClearsOnNextSuccessfulInput(t *testing.T) {
	failNext := true
	s, _ := startLoop(t, Options{ReservedKeys: testKeys(), OnEvent: func(_ *enginert.Runtime, _ enginert.HostEvent) error {
		if failNext {
			failNext = false
			return errors.New("transient failure")
		}
		return nil
	}}, nil)
	s.PostEventWait(tcell.NewEventKey(tcell.KeyF1, 0, 0))
	for {
		if strings.Contains(receive(t, s.shows), "transient failure") {
			break
		}
	}
	s.PostEventWait(tcell.NewEventKey(tcell.KeyF1, 0, 0))
	frame := receive(t, s.shows)
	if strings.Contains(frame, "transient failure") {
		t.Fatalf("diagnostic banner remained stuck after successful input: %q", frame)
	}
}

func TestAltScreenLuaActionDoesNotLeakToSocketWithoutOnEvent(t *testing.T) {
	dir, err := os.MkdirTemp(".", ".alt-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(dir)
	})
	path := filepath.Join(dir, "agent.sock")
	r, err := enginert.Load(`local ui = require('ui')
return {
  view = ui.text { id = 't', text = 'hi' },
  actions = {
    go_inline = function() ui.exit_alt_screen() end
  }
}`)
	if err != nil {
		t.Fatal(err)
	}
	s := &observedScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), shows: make(chan string, 16)}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(30, 5)
	done := make(chan error, 1)
	go func() { done <- runScreen(Options{SocketPath: path, ReservedKeys: testKeys()}, s, r, nil) }()
	receive(t, s.shows)
	t.Cleanup(func() {
		s.PostEventWait(tcell.NewEventKey(tcell.KeyExit, 0, 0))
		if err := receive(t, done); err != nil {
			t.Error(err)
		}
	})

	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	reader := bufio.NewReader(conn)
	if _, err := conn.Write([]byte(`{"method":"message","action":"go_inline"}` + "\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte(`{"method":"events"}` + "\n")); err != nil {
		t.Fatal(err)
	}
	evReply, err := reader.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(evReply, "__alt_screen") {
		t.Fatalf("__alt_screen leaked into socket events: %s", evReply)
	}
}

func TestQueuedActionsRenderBeforeSyncAndDispatchBeforeQuit(t *testing.T) {
	r, err := enginert.Load(loopSource)
	if err != nil {
		t.Fatal(err)
	}
	s := &observedScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), shows: make(chan string, 16)}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(30, 5)
	control := make(chan ControlMsg, 4)
	control <- ControlMsg{Kind: ControlAction, Action: "change"}
	control <- ControlMsg{Kind: ControlSync}
	control <- ControlMsg{Kind: ControlAction, Action: "done"}
	control <- ControlMsg{Kind: ControlQuit}
	var dispatched []string
	err = runScreen(Options{
		Control:      control,
		ReservedKeys: testKeys(),
		OnEvent: func(_ *enginert.Runtime, event enginert.HostEvent) error {
			dispatched = append(dispatched, event.Action)
			return nil
		},
	}, s, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(dispatched) != 1 || dispatched[0] != "done" {
		t.Errorf("expected one done event before quit, got %v", dispatched)
	}
	close(s.shows)
	for frame := range s.shows {
		if strings.Contains(frame, "changed") {
			return
		}
	}
	t.Fatal("sync did not present the change before the next action replaced it")
}

func TestRunCoalescesBurstControlSetAndPatch(t *testing.T) {
	r, err := enginert.Load(`local ui = require('ui')
return {
  view = ui.text { id = 'status', bind = 'stream' }
}`)
	if err != nil {
		t.Fatal(err)
	}
	s := &observedScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8"), shows: make(chan string, 128)}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(30, 5)
	control := make(chan ControlMsg, 32)
	done := make(chan error, 1)
	go func() {
		done <- runScreen(Options{
			FPS:          30,
			Control:      control,
			ReservedKeys: testKeys(),
		}, s, r, nil)
	}()
	receive(t, s.shows)

	for i := 0; i < 20; i++ {
		reply := make(chan error, 1)
		control <- ControlMsg{
			Kind:  ControlSet,
			Key:   "stream",
			Value: fmt.Sprintf("tok-%02d", i),
			Reply: reply,
		}
		if err := receive(t, reply); err != nil {
			t.Fatal(err)
		}
	}

	deadline := time.After(2 * time.Second)
	var lastFrame string
	frames := 0
	for {
		select {
		case frame := <-s.shows:
			frames++
			lastFrame = frame
			if strings.Contains(lastFrame, "tok-19") {
				goto doneFrames
			}
		case <-deadline:
			t.Fatalf("timed out waiting for final coalesced frame, last=%q", lastFrame)
		}
	}
doneFrames:
	reply := make(chan error, 1)
	control <- ControlMsg{Kind: ControlQuit, Reply: reply}
	if err := receive(t, reply); err != nil {
		t.Fatal(err)
	}
	if err := receive(t, done); err != nil {
		t.Fatal(err)
	}
	frames += len(s.shows)
	if !strings.Contains(lastFrame, "tok-19") {
		t.Fatalf("final frame missing tok-19: %q", lastFrame)
	}
	if frames > 4 {
		t.Fatalf("expected burst ControlSet to coalesce into <= 4 frames, got %d", frames)
	}
}
