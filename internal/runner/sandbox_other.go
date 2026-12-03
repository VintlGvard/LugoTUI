//go:build !linux

package runner

import (
	"errors"

	"github.com/gdamore/tcell/v2"
)

func newPlatformScreen() (tcell.Screen, error) { return tcell.NewScreen() }

func runPlatformSandbox(_ Options) error {
	return errors.New("process sandbox requires Linux")
}
