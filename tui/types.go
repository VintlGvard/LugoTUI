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
	ErrPanicRecovered       = runner.ErrPanicRecovered
	ErrQuit                 = runtime.ErrQuit
	ErrAlreadySuspended     = runner.ErrAlreadySuspended
	ErrExecSandbox          = runner.ErrExecSandbox
	ErrCallFromOwner        = runner.ErrCallFromOwner
	ErrNoProgram            = runner.ErrNoProgram
	ErrMutationDuringRender = runtime.ErrMutationDuringRender
	ErrObserverReentry      = runtime.ErrObserverReentry
)

type Node = widgets.Node

type Rect = core.Rect
type AnchorSpec = core.AnchorSpec

const (
	AnchorAbove  = core.AnchorAbove
	AnchorBelow  = core.AnchorBelow
	AnchorLeft   = core.AnchorLeft
	AnchorRight  = core.AnchorRight
	AnchorCursor = core.AnchorCursor
)

type TextPos = core.TextPos

type TextRange = core.TextRange

type SelectionState = core.SelectionState

type WidgetState = state.WidgetState

type EditorSpan = core.EditorSpan

type ListItem = core.ListItem

type HostEvent = runtime.HostEvent

type Effect = runtime.Effect

type Command = core.Command

type CommandGuard = core.CommandGuard

type Clock = core.Clock

type RealClock = core.RealClock

type ClockTimer = core.Timer

type ClockTicker = core.Ticker

type TimerClock = core.TimerClock

type VirtualClock = core.VirtualClock

var NewVirtualClock = core.NewVirtualClock

const (
	OriginProgram = core.OriginProgram
	OriginKeymap  = core.OriginKeymap
	OriginHelp    = core.OriginHelp
	OriginWidget  = core.OriginWidget
	OriginFocus   = core.OriginFocus
	OriginIPC     = core.OriginIPC
	OriginTask    = core.OriginTask
	OriginHost    = core.OriginHost
)

type TaskResult = scheduler.TaskResult

type NodeJSON = protocol.NodeJSON

type Theme = core.Theme

type MouseAction = core.MouseAction

type MouseButton = core.MouseButton

type MouseEvent = core.MouseEvent

const (
	MousePress   = core.MousePress
	MouseRelease = core.MouseRelease
	MouseDrag    = core.MouseDrag
	MouseMove    = core.MouseMove
	MouseWheel   = core.MouseWheel

	MouseNone       = core.MouseNone
	MouseLeft       = core.MouseLeft
	MouseMiddle     = core.MouseMiddle
	MouseRight      = core.MouseRight
	MouseWheelUp    = core.MouseWheelUp
	MouseWheelDown  = core.MouseWheelDown
	MouseWheelLeft  = core.MouseWheelLeft
	MouseWheelRight = core.MouseWheelRight
)

type Style = core.Style

type UnderlineStyle = core.UnderlineStyle

const (
	UnderlineNone   = core.UnderlineNone
	UnderlineSolid  = core.UnderlineSolid
	UnderlineDouble = core.UnderlineDouble
	UnderlineCurly  = core.UnderlineCurly
	UnderlineDotted = core.UnderlineDotted
	UnderlineDashed = core.UnderlineDashed
)

func NewStyle() Style { return core.NewStyle() }

type CapabilityProfile = terminal.CapabilityProfile

func DetectCapabilities(s tcell.Screen) CapabilityProfile { return terminal.DetectCapabilities(s) }
func UnknownCapabilities() CapabilityProfile              { return terminal.UnknownCapabilities() }
func DefaultCapabilities() CapabilityProfile              { return terminal.DefaultCapabilities() }
func ResolveColor(spec string, p CapabilityProfile) tcell.Color {
	return terminal.ResolveColor(spec, p)
}
func ResolveThemeTokens(theme Theme) Theme { return core.ResolveThemeTokens(theme) }

type Clipboard = terminal.Clipboard

type ContextClipboard = terminal.ContextClipboard

type SystemClipboard = terminal.SystemClipboard

type SystemClipboardOptions = terminal.SystemClipboardOptions

type OSC52Clipboard = terminal.OSC52Clipboard

type CompositeClipboard = terminal.CompositeClipboard

type CompositeClipboardOptions = terminal.CompositeClipboardOptions

type CompositeWritePolicy = terminal.CompositeWritePolicy

const (
	WritePrimaryThenFallback = terminal.WritePrimaryThenFallback
	WriteBoth                = terminal.WriteBoth
	WritePrimaryOnly         = terminal.WritePrimaryOnly
)

var (
	ErrClipboardSandboxDisabled = terminal.ErrClipboardSandboxDisabled
	ErrClipboardUnavailable     = terminal.ErrClipboardUnavailable
	ErrClipboardOversize        = terminal.ErrClipboardOversize
)

type StateObserver = state.Observer

type ReservedKeys = runner.ReservedKeys

func DefaultReservedKeys() ReservedKeys { return runner.DefaultReservedKeys() }
func AppReservedKeys() ReservedKeys     { return runner.AppReservedKeys() }

type KeyBinding = core.KeyBinding

type KeyBindingRegistry = core.KeyBindingRegistry

func NewKeyBinding(keys []string, action, description string) KeyBinding {
	return core.NewKeyBinding(keys, action, description)
}

func NewKeyBindingRegistry(bindings ...KeyBinding) *KeyBindingRegistry {
	return core.NewKeyBindingRegistry(bindings...)
}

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

func NewSystemClipboard() *SystemClipboard {
	return terminal.NewSystemClipboard()
}

func NewSystemClipboardWithOptions(opts SystemClipboardOptions) *SystemClipboard {
	return terminal.NewSystemClipboardWithOptions(opts)
}

func NewCompositeClipboard(opts CompositeClipboardOptions) *CompositeClipboard {
	return terminal.NewCompositeClipboard(opts)
}

func SanitizeTitle(title string) string { return terminal.SanitizeTitle(title) }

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
