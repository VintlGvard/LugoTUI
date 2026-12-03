package runner

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/VintlGvard/LugoTUI/internal/runtime"
	"github.com/gdamore/tcell/v2"
	"golang.org/x/sys/windows"
)

func TestWindowsConsoleRestore(t *testing.T) {
	const childArg = "lugotui-conpty-child"
	if slices.Contains(os.Args, childArg) {
		var before, after uint32
		input, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer input.Close()
		handle := windows.Handle(input.Fd())
		if err := windows.GetConsoleMode(handle, &before); err != nil {
			t.Fatal(err)
		}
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
		if err := windows.GetConsoleMode(handle, &after); err != nil || after != before {
			t.Fatalf("console input mode after exit: %#x, want %#x (%v)", after, before, err)
		}
		return
	}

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
	args, err := windows.UTF16PtrFromString(windows.ComposeCommandLine([]string{executable, "-test.run=^TestWindowsConsoleRestore$", "-test.v", "--", childArg}))
	if err != nil {
		t.Fatal(err)
	}
	startup := windows.StartupInfoEx{
		StartupInfo:             windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfoEx{}))},
		ProcThreadAttributeList: attr.List(),
	}
	var process windows.ProcessInformation
	if err := windows.CreateProcess(nil, args, nil, nil, false, windows.EXTENDED_STARTUPINFO_PRESENT, nil, nil, &startup.StartupInfo, &process); err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(process.Thread)
	defer windows.CloseHandle(process.Process)
	defer windows.TerminateProcess(process.Process, 1)

	frames := make(chan string, 2)
	readFailure := make(chan error, 1)
	go watchConsoleFrames(read, frames, readFailure)
	await := func(expected string) {
		t.Helper()
		select {
		case frame := <-frames:
			if frame != expected {
				t.Fatalf("frame = %q, want %q", frame, expected)
			}
		case err := <-readFailure:
			t.Fatal(err)
		case <-time.After(8 * time.Second):
			t.Fatalf("did not see %q", expected)
		}
	}
	await("first-frame")
	if err := windows.ResizePseudoConsole(console, windows.Coord{X: 110, Y: 26}); err != nil {
		t.Fatal(err)
	}
	await("resized-frame")
	if _, err := write.Write([]byte{0x11}); err != nil {
		t.Fatal(err)
	}
	if result, err := windows.WaitForSingleObject(process.Process, 8000); err != nil || result != windows.WAIT_OBJECT_0 {
		t.Fatalf("child did not exit after Ctrl+Q: %d (%v)", result, err)
	}
	var code uint32
	if err := windows.GetExitCodeProcess(process.Process, &code); err != nil || code != 0 {
		t.Fatalf("child exit %d: %v", code, err)
	}
}

func watchConsoleFrames(reader io.Reader, frames chan<- string, readFailure chan<- error) {
	chunk := make([]byte, 4096)
	var recent []byte
	markers := []string{"first-frame", "resized-frame"}
	for {
		n, err := reader.Read(chunk)
		recent = append(recent, chunk[:n]...)
		for len(markers) > 0 && bytes.Contains(recent, []byte(markers[0])) {
			frames <- markers[0]
			markers = markers[1:]
		}
		if len(recent) > 8192 {
			recent = append(recent[:0], recent[len(recent)-8192:]...)
		}
		if err != nil {
			if len(markers) > 0 || !errors.Is(err, io.EOF) {
				readFailure <- fmt.Errorf("console output: %w (%q)", err, recent)
			}
			return
		}
	}
}
