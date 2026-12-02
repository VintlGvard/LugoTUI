package tui

import (
	"io"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
	"github.com/VintlGvard/LugoTUI/internal/runner"
	"github.com/VintlGvard/LugoTUI/internal/runtime"
	"github.com/VintlGvard/LugoTUI/internal/scheduler"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

var (
	ErrPanicRecovered = runner.ErrPanicRecovered
	ErrQuit           = runtime.ErrQuit
)

type Node = widgets.Node

type Rect = core.Rect

type WidgetState = state.WidgetState

type HostEvent = runtime.HostEvent

type Effect = runtime.Effect

type Command = core.Command

type CommandGuard = core.CommandGuard

const (
	OriginProgram = core.OriginProgram
	OriginKeymap  = core.OriginKeymap
	OriginHelp    = core.OriginHelp
	OriginWidget  = core.OriginWidget
	OriginIPC     = core.OriginIPC
	OriginTask    = core.OriginTask
	OriginHost    = core.OriginHost
)

type TaskResult = scheduler.TaskResult

type NodeJSON = protocol.NodeJSON

type Theme = core.Theme

type Clipboard = terminal.Clipboard

type OSC52Clipboard = terminal.OSC52Clipboard

type StateObserver = state.Observer

type ReservedKeys = runner.ReservedKeys

type ProtocolError = protocol.ProtocolError

type InputFilter func(tcell.Event) tcell.Event

type EventHandler func(*Runtime, HostEvent) error

type ActionHandler func(*Runtime, any) error

type ViewFunc func(*Runtime) *Node

type EventMiddleware func(EventHandler) EventHandler

type Renderer interface {
	Draw(screen tcell.Screen, rt *Runtime, diagnostic string)
}

type RendererFunc func(screen tcell.Screen, rt *Runtime, diagnostic string)

func (f RendererFunc) Draw(screen tcell.Screen, rt *Runtime, diagnostic string) {
	f(screen, rt, diagnostic)
}

func NewOSC52Clipboard(out io.Writer) *OSC52Clipboard {
	return terminal.NewOSC52Clipboard(out)
}

func DefaultTheme() Theme    { return core.DefaultTheme() }
func TokyoNightTheme() Theme { return core.TokyoNightTheme() }
func CatppuccinTheme() Theme { return core.CatppuccinTheme() }
func DraculaTheme() Theme    { return core.DraculaTheme() }
func NordTheme() Theme       { return core.NordTheme() }

const (
	CodeInvalidJSON       = protocol.CodeInvalidJSON
	CodeUnknownCommand    = protocol.CodeUnknownCommand
	CodeValidationError   = protocol.CodeValidationError
	CodeRevisionConflict  = protocol.CodeRevisionConflict
	CodeLuaError          = protocol.CodeLuaError
	CodeTaskLimitExceeded = protocol.CodeTaskLimitExceeded
	CodeInternalError     = protocol.CodeInternalError
)

func ErrorCode(err error) string { return protocol.ErrorCode(err) }
