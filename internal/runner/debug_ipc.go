package runner

import (
	"errors"
	"os"
)

var errDebugIPCSandbox = errors.New("debug IPC is unavailable in the process sandbox")

func validateDebugIPC(options Options) error {
	if os.Getenv("LUGOTUI_SANDBOXED") == "1" {
		return errDebugIPCSandbox
	}
	if options.SocketPath == "" || options.Check || options.Snapshot {
		return errors.New("debug IPC requires a live socket (disable check or snapshot mode)")
	}
	return nil
}
