package transport

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestNamedPipeRoundTripAndShutdown(t *testing.T) {
	path := fmt.Sprintf(`\\.\pipe\lugotui-test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	pointer, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	requests := make(chan AgentRequest)
	done := make(chan struct{})
	stop, err := ServeAgent(path, requests, done)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	handle, err := windows.CreateFile(pointer, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	client := os.NewFile(uintptr(handle), path)
	defer client.Close()

	want, err := currentUserPipeSecurity()
	if err != nil {
		t.Fatal(err)
	}
	actual, err := windows.GetSecurityInfo(handle, windows.SE_KERNEL_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	expected := strings.Replace(want.String(), ";;GA;;;", ";;FA;;;", 1)
	if got := actual.String(); got != expected {
		t.Fatalf("pipe DACL = %q, want %q", got, expected)
	}
	if _, err := client.Write([]byte("{\"method\":\"snapshot\"}\n")); err != nil {
		t.Fatal(err)
	}
	select {
	case request := <-requests:
		if got := string(request.Data); got != `{"method":"snapshot"}` {
			t.Fatalf("request = %q", got)
		}
		request.Reply <- []byte(`{"ok":true}`)
	case <-time.After(5 * time.Second):
		t.Fatal("pipe request timed out")
	}
	read := bufio.NewReader(client)
	if line, err := read.ReadString('\n'); err != nil || line != "{\"ok\":true}\n" {
		t.Fatalf("response = %q, error = %v", line, err)
	}
	close(done)
	stop()
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if extra, err := windows.CreateFile(pointer, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0); !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		if err == nil {
			windows.CloseHandle(extra)
		}
		t.Fatalf("pipe after shutdown: %v", err)
	}
}
