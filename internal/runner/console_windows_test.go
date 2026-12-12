package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/VintlGvard/LugoTUI/internal/runtime"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func runConPTYSession(t *testing.T, childTest, childArg string, extraEnv map[string]string, markers []string, drive func(console windows.Handle, write io.Writer, await func(string))) {
	t.Helper()
	input, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer write.Close()
	read, output, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	defer output.Close()
	var console windows.Handle
	if err := windows.CreatePseudoConsole(windows.Coord{X: 80, Y: 24}, windows.Handle(input.Fd()), windows.Handle(output.Fd()), 0, &console); err != nil {
		t.Fatal(err)
	}
	defer windows.ClosePseudoConsole(console)
	attr, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		t.Fatal(err)
	}
	defer attr.Delete()
	consoleValue := *(*unsafe.Pointer)(unsafe.Pointer(&console))
	if err := attr.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, consoleValue, unsafe.Sizeof(console)); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	args, err := windows.UTF16PtrFromString(windows.ComposeCommandLine([]string{executable, "-test.run=^" + childTest + "$", "-test.v", "--", childArg}))
	if err != nil {
		t.Fatal(err)
	}
	var envBlock *uint16
	if len(extraEnv) > 0 {
		env := os.Environ()
		for k, v := range extraEnv {
			env = append(env, k+"="+v)
		}
		block := strings.Join(env, "\x00") + "\x00\x00"
		utf16Env := make([]uint16, 0, len(block))
		for _, r := range block {
			utf16Env = append(utf16Env, uint16(r))
		}
		envBlock = &utf16Env[0]
	}
	startup := windows.StartupInfoEx{
		StartupInfo:             windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfoEx{}))},
		ProcThreadAttributeList: attr.List(),
	}
	flags := uint32(windows.EXTENDED_STARTUPINFO_PRESENT)
	if envBlock != nil {
		flags |= windows.CREATE_UNICODE_ENVIRONMENT
	}
	var process windows.ProcessInformation
	if err := windows.CreateProcess(nil, args, nil, nil, false, flags, envBlock, nil, &startup.StartupInfo, &process); err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(process.Thread)
	defer windows.CloseHandle(process.Process)
	defer windows.TerminateProcess(process.Process, 1)

	frames := make(chan string, len(markers)+4)
	readFailure := make(chan error, 1)
	var tailMu sync.Mutex
	var tail []byte
	go watchConsoleMarkers(read, markers, frames, readFailure, &tailMu, &tail)
	seen := map[string]bool{}
	await := func(expected string) {
		t.Helper()
		for !seen[expected] {
			select {
			case frame := <-frames:
				seen[frame] = true
			case err := <-readFailure:
				t.Fatal(err)
			case <-time.After(10 * time.Second):
				tailMu.Lock()
				snap := string(tail)
				tailMu.Unlock()
				t.Fatalf("did not see %q (seen=%v tail=%q)", expected, seen, snap)
			}
		}
	}

	drive(console, write, await)

	if result, err := windows.WaitForSingleObject(process.Process, 10000); err != nil || result != windows.WAIT_OBJECT_0 {
		t.Fatalf("child did not exit after Ctrl+Q: %d (%v)", result, err)
	}
	var code uint32
	if err := windows.GetExitCodeProcess(process.Process, &code); err != nil || code != 0 {
		t.Fatalf("child exit %d: %v", code, err)
	}
}

func openConPTYHandles(t *testing.T) (inHandle, outHandle windows.Handle, inMode, outMode uint32, cleanup func()) {
	t.Helper()
	input, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	output, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		input.Close()
		t.Fatal(err)
	}
	inHandle = windows.Handle(input.Fd())
	outHandle = windows.Handle(output.Fd())
	if err := windows.GetConsoleMode(inHandle, &inMode); err != nil {
		input.Close()
		output.Close()
		t.Fatal(err)
	}
	if err := windows.GetConsoleMode(outHandle, &outMode); err != nil {
		input.Close()
		output.Close()
		t.Fatal(err)
	}
	return inHandle, outHandle, inMode, outMode, func() {
		input.Close()
		output.Close()
	}
}

func assertConPTYModesRestored(t *testing.T, inHandle, outHandle windows.Handle, wantIn, wantOut uint32) {
	t.Helper()
	var afterIn, afterOut uint32
	if err := windows.GetConsoleMode(inHandle, &afterIn); err != nil || afterIn != wantIn {
		t.Fatalf("console input mode after exit: %#x, want %#x (%v)", afterIn, wantIn, err)
	}
	if err := windows.GetConsoleMode(outHandle, &afterOut); err != nil || afterOut != wantOut {
		t.Fatalf("console output mode after exit: %#x, want %#x (%v)", afterOut, wantOut, err)
	}
}

func TestWindowsConsoleRestore(t *testing.T) {
	const childArg = "lugotui-conpty-child"
	if slices.Contains(os.Args, childArg) {
		inH, outH, beforeIn, beforeOut, cleanup := openConPTYHandles(t)
		defer cleanup()
		if err := RunOptions(Options{
			Source: `return {view=ui.text{id="status",text="first-frame"}}`,
			Renderer: runtime.RendererFunc(func(s tcell.Screen, r *runtime.Runtime, diagnostic string) {
				w, _ := s.Size()
				if w >= 100 {
					r.Draw(s, "resized-frame")
					return
				}
				r.Draw(s, diagnostic)
			}),
		}); err != nil {
			t.Fatal(err)
		}
		assertConPTYModesRestored(t, inH, outH, beforeIn, beforeOut)
		return
	}

	runConPTYSession(t, "TestWindowsConsoleRestore", childArg, nil, []string{"first-frame", "resized-frame"}, func(console windows.Handle, write io.Writer, await func(string)) {
		await("first-frame")
		if err := windows.ResizePseudoConsole(console, windows.Coord{X: 110, Y: 26}); err != nil {
			t.Fatal(err)
		}
		await("resized-frame")
		if _, err := write.Write([]byte{0x11}); err != nil {
			t.Fatal(err)
		}
	})
}

func TestWindowsConPTYLifecycle(t *testing.T) {
	if os.Getenv("LUGOTUI_CONPTY_EXEC") == "1" {
		fmt.Print("CHILD_DONE")
		return
	}
	const childArg = "lugotui-conpty-lifecycle-child"
	if slices.Contains(os.Args, childArg) {
		inH, outH, beforeIn, beforeOut, cleanup := openConPTYHandles(t)
		defer cleanup()
		conOut, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer conOut.Close()
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		resumeName, err := windows.UTF16PtrFromString(os.Getenv("LUGOTUI_CONPTY_RESUME_EVENT"))
		if err != nil {
			t.Fatal(err)
		}
		controlCh := make(chan ControlMsg, 8)
		if err := RunOptions(Options{
			Control: controlCh,
			ViewFunc: func(rt *runtime.Runtime) *widgets.Node {
				pasteLine := ""
				if rt.String("inp_val", "") == "hi 界 мир" {
					w, h := rt.ViewportSize()
					pasteLine = fmt.Sprintf("PASTE_OK|%dx%d", w, h)
				}
				return widgets.Column(
					widgets.Textf("LIFE|%s|%s|%s", rt.String("exec", "WAIT"), rt.String("susp", "WAIT"), rt.String("post", "")).SetID("status"),
					widgets.Input("inp_val").SetID("inp"),
					widgets.Button("OK", "clicked").SetID("btn"),
					widgets.Text(rt.String("click", "")).SetID("click"),
					widgets.Text(rt.String("blur", "")).SetID("blur"),
					widgets.Text(rt.String("focus", "")).SetID("focus"),
					widgets.Text(pasteLine).SetID("paste"),
				).SetID("root").Key("e", "do_exec").Key("s", "do_suspend").Key("z", "do_post")
			},
			OnReady: func(rt *runtime.Runtime) {
				_ = rt.SetFocus("inp")
			},
			OnFocus: func(rt *runtime.Runtime, focused bool) error {
				if !focused {
					return rt.Set("blur", "WINDOW_LOST")
				}
				if rt.String("blur", "") != "" {
					return rt.Set("focus", "WINDOW_BACK")
				}
				return nil
			},
			GoActions: map[string]func(*runtime.Runtime, map[string]any) error{
				"clicked": func(rt *runtime.Runtime, _ map[string]any) error {
					return rt.Set("click", "CLICK_OK")
				},
				"do_exec": func(rt *runtime.Runtime, _ map[string]any) error {
					go func() {
						cmd := exec.Command(exe, "-test.run=^TestWindowsConPTYLifecycle$")
						cmd.Env = append(os.Environ(), "LUGOTUI_CONPTY_EXEC=1")
						cmd.Stdout = conOut
						cmd.Stderr = conOut
						doneCh := make(chan error, 1)
						controlCh <- ControlMsg{
							Kind:    ControlExec,
							ExecCmd: cmd,
							Ctx:     context.Background(),
							ExecDone: func(e error) {
								doneCh <- e
							},
						}
						if de := <-doneCh; de != nil {
							controlCh <- ControlMsg{Kind: ControlSet, Key: "exec", Value: "ERR:" + de.Error()}
							return
						}
						controlCh <- ControlMsg{Kind: ControlSet, Key: "exec", Value: "EXEC_OK"}
					}()
					return nil
				},
				"do_suspend": func(rt *runtime.Runtime, _ map[string]any) error {
					go func() {
						doneCh := make(chan error, 1)
						controlCh <- ControlMsg{
							Kind: ControlSuspend,
							Ctx:  context.Background(),
							SuspendFn: func() error {
								evt, err := windows.OpenEvent(windows.SYNCHRONIZE, false, resumeName)
								if err != nil {
									return err
								}
								defer windows.CloseHandle(evt)
								_, _ = conOut.WriteString("SUSP_ENTER")
								res, err := windows.WaitForSingleObject(evt, 8000)
								if err != nil || res != windows.WAIT_OBJECT_0 {
									return fmt.Errorf("resume wait %d: %w", res, err)
								}
								return nil
							},
							ExecDone: func(e error) {
								doneCh <- e
							},
						}
						if se := <-doneCh; se != nil {
							controlCh <- ControlMsg{Kind: ControlSet, Key: "susp", Value: "ERR:" + se.Error()}
							return
						}
						controlCh <- ControlMsg{Kind: ControlSet, Key: "susp", Value: "SUSP_OK"}
					}()
					return nil
				},
				"do_post": func(rt *runtime.Runtime, _ map[string]any) error {
					return rt.Set("post", "Z_OK")
				},
			},
			Renderer: runtime.RendererFunc(func(s tcell.Screen, rt *runtime.Runtime, diagnostic string) {
				rt.Draw(s, diagnostic)
			}),
		}); err != nil {
			t.Fatal(err)
		}
		assertConPTYModesRestored(t, inH, outH, beforeIn, beforeOut)
		return
	}

	evtName := fmt.Sprintf("Local\\lugotui-conpty-resume-%d", time.Now().UnixNano())
	evtPtr, err := windows.UTF16PtrFromString(evtName)
	if err != nil {
		t.Fatal(err)
	}
	evt, err := windows.CreateEvent(nil, 1, 0, evtPtr)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(evt)

	markers := []string{
		"LIFE|WAIT|WAIT|",
		"PASTE_OK|80x24",
		"WINDOW_LOST",
		"WINDOW_BACK",
		"CLICK_OK",
		"CHILD_DONE",
		"EXEC_OK",
		"SUSP_ENTER",
		"SUSP_OK",
		"PASTE_OK|110x26",
		"Z_OK",
	}
	runConPTYSession(t, "TestWindowsConPTYLifecycle", childArg, map[string]string{
		"LUGOTUI_CONPTY_RESUME_EVENT": evtName,
	}, markers, func(console windows.Handle, write io.Writer, await func(string)) {
		await("LIFE|WAIT|WAIT|")
		if _, err := write.Write([]byte("hi \x1b[200~界 мир\x1b[201~")); err != nil {
			t.Fatal(err)
		}
		await("PASTE_OK|80x24")
		if _, err := write.Write([]byte("\x1b[O")); err != nil {
			t.Fatal(err)
		}
		await("WINDOW_LOST")
		if _, err := write.Write([]byte("\x1b[I")); err != nil {
			t.Fatal(err)
		}
		await("WINDOW_BACK")
		if _, err := write.Write([]byte("\x1b[<0;3;3M\x1b[<0;3;3m")); err != nil {
			t.Fatal(err)
		}
		await("CLICK_OK")
		if _, err := write.Write([]byte("e")); err != nil {
			t.Fatal(err)
		}
		await("CHILD_DONE")
		await("EXEC_OK")
		if _, err := write.Write([]byte("s")); err != nil {
			t.Fatal(err)
		}
		await("SUSP_ENTER")
		if err := windows.ResizePseudoConsole(console, windows.Coord{X: 110, Y: 26}); err != nil {
			t.Fatal(err)
		}
		if err := windows.SetEvent(evt); err != nil {
			t.Fatal(err)
		}
		await("SUSP_OK")
		await("PASTE_OK|110x26")
		if _, err := write.Write([]byte("z")); err != nil {
			t.Fatal(err)
		}
		await("Z_OK")
		if _, err := write.Write([]byte{0x11}); err != nil {
			t.Fatal(err)
		}
	})
}

func watchConsoleMarkers(reader io.Reader, expected []string, frames chan<- string, readFailure chan<- error, tailMu *sync.Mutex, tail *[]byte) {
	chunk := make([]byte, 4096)
	var recent []byte
	markers := slices.Clone(expected)
	for {
		n, err := reader.Read(chunk)
		recent = append(recent, chunk[:n]...)
		if len(recent) > 8192 {
			recent = append(recent[:0], recent[len(recent)-8192:]...)
		}
		tailMu.Lock()
		*tail = append((*tail)[:0], recent...)
		tailMu.Unlock()
		for i := 0; i < len(markers); {
			if bytes.Contains(recent, []byte(markers[i])) {
				frames <- markers[i]
				markers = slices.Delete(markers, i, i+1)
				continue
			}
			i++
		}
		if err != nil {
			if len(markers) > 0 || !errors.Is(err, io.EOF) {
				readFailure <- fmt.Errorf("console output: %w (%q)", err, recent)
			}
			return
		}
	}
}
