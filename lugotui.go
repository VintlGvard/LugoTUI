package lugotui

import (
	"io"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

type (
	ChoiceOption              = tui.ChoiceOption
	Program                   = tui.Program
	Option                    = tui.Option
	Options                   = tui.Options
	Runtime                   = tui.Runtime
	ViewFunc                  = tui.ViewFunc
	HostEvent                 = tui.HostEvent
	Effect                    = tui.Effect
	Command                   = tui.Command
	CommandGuard              = tui.CommandGuard
	Clock                     = tui.Clock
	RealClock                 = tui.RealClock
	ClockTimer                = tui.ClockTimer
	ClockTicker               = tui.ClockTicker
	TimerClock                = tui.TimerClock
	VirtualClock              = tui.VirtualClock
	EventHandler              = tui.EventHandler
	EventMiddleware           = tui.EventMiddleware
	ActionHandler             = tui.ActionHandler
	InputFilter               = tui.InputFilter
	StateObserver             = tui.StateObserver
	Renderer                  = tui.Renderer
	RendererFunc              = tui.RendererFunc
	Clipboard                 = tui.Clipboard
	ContextClipboard          = tui.ContextClipboard
	SystemClipboard           = tui.SystemClipboard
	SystemClipboardOptions    = tui.SystemClipboardOptions
	CompositeClipboard        = tui.CompositeClipboard
	CompositeClipboardOptions = tui.CompositeClipboardOptions
	CompositeWritePolicy      = tui.CompositeWritePolicy
	OSC52Clipboard            = tui.OSC52Clipboard
	Node                      = tui.Node
	Rect                      = tui.Rect
	AnchorSpec                = tui.AnchorSpec
	TextPos                   = tui.TextPos
	TextRange                 = tui.TextRange
	SelectionState            = tui.SelectionState
	WidgetState               = tui.WidgetState
	EditorSpan                = tui.EditorSpan
	TaskResult                = tui.TaskResult
	Theme                     = tui.Theme
	MouseAction               = tui.MouseAction
	MouseButton               = tui.MouseButton
	MouseEvent                = tui.MouseEvent
	Style                     = tui.Style
	UnderlineStyle            = tui.UnderlineStyle
	Layer                     = tui.Layer
	CursorStyle               = tui.CursorStyle
	CapabilityProfile         = tui.CapabilityProfile
	TableColumn               = tui.TableColumn
	TableColumnSpec           = tui.TableColumnSpec
	TableRow                  = tui.TableRow
	ListItem                  = tui.ListItem
	TreeItem                  = tui.TreeItem
	TreeItemSpec              = tui.TreeItemSpec
	FileEntry                 = tui.FileEntry
	HelpBinding               = tui.HelpBinding
	HighlightSpan             = tui.HighlightSpan
	StyledSpan                = tui.StyledSpan
	StyledLine                = tui.StyledLine
	StyledDocument            = tui.StyledDocument
	MarkdownOptions           = tui.MarkdownOptions
	MarkdownStream            = tui.MarkdownStream
	MarkdownBlock             = tui.MarkdownBlock
	SyntaxHighlighter         = tui.SyntaxHighlighter
	SyntaxToken               = tui.SyntaxToken
	SyntaxKind                = tui.SyntaxKind
	BorderGlyphs              = tui.BorderGlyphs
	BorderSides               = tui.BorderSides
	Canvas                    = tui.Canvas
	CursorCanvas              = tui.CursorCanvas
	ClusterCanvas             = tui.ClusterCanvas
	BlendCanvas               = tui.BlendCanvas
	Surface                   = tui.Surface
	ReservedKeys              = tui.ReservedKeys
	KeyBinding                = tui.KeyBinding
	KeyBindingRegistry        = tui.KeyBindingRegistry
	NodeJSON                  = tui.NodeJSON
	ProtocolError             = tui.ProtocolError
)

const (
	CodeInvalidJSON       = tui.CodeInvalidJSON
	CodeUnknownCommand    = tui.CodeUnknownCommand
	CodeValidationError   = tui.CodeValidationError
	CodeRevisionConflict  = tui.CodeRevisionConflict
	CodeLuaError          = tui.CodeLuaError
	CodeTaskLimitExceeded = tui.CodeTaskLimitExceeded
	CodeInternalError     = tui.CodeInternalError

	OriginProgram = tui.OriginProgram
	OriginKeymap  = tui.OriginKeymap
	OriginHelp    = tui.OriginHelp
	OriginWidget  = tui.OriginWidget
	OriginFocus   = tui.OriginFocus
	OriginIPC     = tui.OriginIPC
	OriginTask    = tui.OriginTask
	OriginHost    = tui.OriginHost

	SyntaxPlain       = tui.SyntaxPlain
	SyntaxKeyword     = tui.SyntaxKeyword
	SyntaxString      = tui.SyntaxString
	SyntaxComment     = tui.SyntaxComment
	SyntaxNumber      = tui.SyntaxNumber
	SyntaxType        = tui.SyntaxType
	SyntaxFunction    = tui.SyntaxFunction
	SyntaxDiffAdd     = tui.SyntaxDiffAdd
	SyntaxDiffRemove  = tui.SyntaxDiffRemove
	SyntaxDiffContext = tui.SyntaxDiffContext
	SyntaxDiffHeader  = tui.SyntaxDiffHeader
	SyntaxDiffHunk    = tui.SyntaxDiffHunk

	WritePrimaryThenFallback = tui.WritePrimaryThenFallback
	WriteBoth                = tui.WriteBoth
	WritePrimaryOnly         = tui.WritePrimaryOnly

	MousePress      = tui.MousePress
	MouseRelease    = tui.MouseRelease
	MouseDrag       = tui.MouseDrag
	MouseMove       = tui.MouseMove
	MouseWheel      = tui.MouseWheel
	MouseNone       = tui.MouseNone
	MouseLeft       = tui.MouseLeft
	MouseMiddle     = tui.MouseMiddle
	MouseRight      = tui.MouseRight
	MouseWheelUp    = tui.MouseWheelUp
	MouseWheelDown  = tui.MouseWheelDown
	MouseWheelLeft  = tui.MouseWheelLeft
	MouseWheelRight = tui.MouseWheelRight

	UnderlineNone   = tui.UnderlineNone
	UnderlineSolid  = tui.UnderlineSolid
	UnderlineDouble = tui.UnderlineDouble
	UnderlineCurly  = tui.UnderlineCurly
	UnderlineDotted = tui.UnderlineDotted
	UnderlineDashed = tui.UnderlineDashed

	LayerBase     = tui.LayerBase
	LayerPopup    = tui.LayerPopup
	LayerDialog   = tui.LayerDialog
	LayerToast    = tui.LayerToast
	LayerCritical = tui.LayerCritical
	AnchorAbove   = tui.AnchorAbove
	AnchorBelow   = tui.AnchorBelow
	AnchorLeft    = tui.AnchorLeft
	AnchorRight   = tui.AnchorRight
	AnchorCursor  = tui.AnchorCursor

	CursorDefault           = tui.CursorDefault
	CursorBlock             = tui.CursorBlock
	CursorBar               = tui.CursorBar
	CursorUnderline         = tui.CursorUnderline
	CursorBlinkingBlock     = tui.CursorBlinkingBlock
	CursorSteadyBlock       = tui.CursorSteadyBlock
	CursorBlinkingBar       = tui.CursorBlinkingBar
	CursorSteadyBar         = tui.CursorSteadyBar
	CursorBlinkingUnderline = tui.CursorBlinkingUnderline
	CursorSteadyUnderline   = tui.CursorSteadyUnderline
)

var (
	BorderSingle  = tui.BorderSingle
	BorderRounded = tui.BorderRounded
	BorderDouble  = tui.BorderDouble
	BorderThick   = tui.BorderThick
	BorderASCII   = tui.BorderASCII
)

var (
	ErrPanicRecovered             = tui.ErrPanicRecovered
	ErrQuit                       = tui.ErrQuit
	ErrAlreadySuspended           = tui.ErrAlreadySuspended
	ErrExecSandbox                = tui.ErrExecSandbox
	ErrCallFromOwner              = tui.ErrCallFromOwner
	ErrNoProgram                  = tui.ErrNoProgram
	ErrMutationDuringRender       = tui.ErrMutationDuringRender
	ErrObserverReentry            = tui.ErrObserverReentry
	ErrClipboardSandboxDisabled   = tui.ErrClipboardSandboxDisabled
	ErrClipboardUnavailable       = tui.ErrClipboardUnavailable
	ErrClipboardOversize          = tui.ErrClipboardOversize
	NewSystemClipboard            = tui.NewSystemClipboard
	NewSystemClipboardWithOptions = tui.NewSystemClipboardWithOptions
	NewCompositeClipboard         = tui.NewCompositeClipboard
	NewProgram                    = tui.NewProgram
	RunApp                        = tui.RunApp
	RunSource                     = tui.RunSource
	QuickRun                      = tui.QuickRun
	QuickView                     = tui.QuickView
	QuickViewFunc                 = tui.QuickViewFunc
	Run                           = tui.Run
	RunOptions                    = tui.RunOptions
	Load                          = tui.Load
	LoadNamed                     = tui.LoadNamed
	LoadView                      = tui.LoadView
	LoadViewFunc                  = tui.LoadViewFunc
	DefaultTheme                  = tui.DefaultTheme
	TokyoNightTheme               = tui.TokyoNightTheme
	CatppuccinTheme               = tui.CatppuccinTheme
	DraculaTheme                  = tui.DraculaTheme
	NordTheme                     = tui.NordTheme
	ResolveThemeTokens            = tui.ResolveThemeTokens
	NewStyle                      = tui.NewStyle
	NewStyledDocument             = tui.NewStyledDocument
	ParseMarkdown                 = tui.ParseMarkdown
	RichView                      = tui.RichView
	CodeBlock                     = tui.CodeBlock
	DiffView                      = tui.DiffView
	WrapStyledLines               = tui.WrapStyledLines
	ParseANSI                     = tui.ParseANSI
	NewSyntaxHighlighter          = tui.NewSyntaxHighlighter
	DefaultReservedKeys           = tui.DefaultReservedKeys
	AppReservedKeys               = tui.AppReservedKeys
	NewKeyBinding                 = tui.NewKeyBinding
	NewKeyBindingRegistry         = tui.NewKeyBindingRegistry
	DetectCapabilities            = tui.DetectCapabilities
	UnknownCapabilities           = tui.UnknownCapabilities
	DefaultCapabilities           = tui.DefaultCapabilities
	ResolveColor                  = tui.ResolveColor
	BorderTop                     = tui.BorderTop
	BorderRight                   = tui.BorderRight
	BorderBottom                  = tui.BorderBottom
	BorderLeft                    = tui.BorderLeft
	BorderAll                     = tui.BorderAll
	BorderNone                    = tui.BorderNone
	NewSurface                    = tui.NewSurface
	NewVirtualClock               = tui.NewVirtualClock
	Demo                          = tui.Demo
	ErrorCode                     = tui.ErrorCode
	WithAppFile                   = tui.WithAppFile
	WithSource                    = tui.WithSource
	WithLuaFS                     = tui.WithLuaFS
	WithLuaRoot                   = tui.WithLuaRoot
	WithHotReloadInterval         = tui.WithHotReloadInterval
	WithDevTools                  = tui.WithDevTools
	WithIPCDebug                  = tui.WithIPCDebug
	WithDevToolsKey               = tui.WithDevToolsKey
	WithDevToolsModelPaths        = tui.WithDevToolsModelPaths
	WithView                      = tui.WithView
	WithViewFunc                  = tui.WithViewFunc
	WithSlot                      = tui.WithSlot
	WithInitialData               = tui.WithInitialData
	WithState                     = tui.WithState
	WithAction                    = tui.WithAction
	WithSocket                    = tui.WithSocket
	WithSandbox                   = tui.WithSandbox
	WithCheck                     = tui.WithCheck
	WithSnapshot                  = tui.WithSnapshot
	WithReservedKeys              = tui.WithReservedKeys
	WithTheme                     = tui.WithTheme
	WithOnEvent                   = tui.WithOnEvent
	WithHandlers                  = tui.WithHandlers
	WithMiddleware                = tui.WithMiddleware
	WithInputFilter               = tui.WithInputFilter
	WithStateObserver             = tui.WithStateObserver
	WithCommandGuard              = tui.WithCommandGuard
	WithRenderer                  = tui.WithRenderer
	WithRendererFunc              = tui.WithRendererFunc
	WithClipboard                 = tui.WithClipboard
	WithScreen                    = tui.WithScreen
	WithAltScreen                 = tui.WithAltScreen
	WithInline                    = tui.WithInline
	WithMouse                     = tui.WithMouse
	WithPaste                     = tui.WithPaste
	WithFPS                       = tui.WithFPS
	WithoutPanicRecovery          = tui.WithoutPanicRecovery
	WithOnReady                   = tui.WithOnReady
	WithTitle                     = tui.WithTitle
	WithFocusEvents               = tui.WithFocusEvents
	WithOnFocus                   = tui.WithOnFocus
	WithLeader                    = tui.WithLeader
	WithClock                     = tui.WithClock
	WithKeyBindings               = tui.WithKeyBindings
	WithCopyOnSelect              = tui.WithCopyOnSelect
	SanitizeTitle                 = tui.SanitizeTitle

	NewNode          = tui.NewNode
	Column           = tui.Column
	Grid             = tui.Grid
	Row              = tui.Row
	Box              = tui.Box
	Overlay          = tui.Overlay
	Portal           = tui.Portal
	Spacer           = tui.Spacer
	Panel            = tui.Panel
	Scroll           = tui.Scroll
	Modal            = tui.Modal
	Dialog           = tui.Dialog
	ConfirmDialog    = tui.ConfirmDialog
	CommandPalette   = tui.CommandPalette
	Text             = tui.Text
	Textf            = tui.Textf
	Button           = tui.Button
	Checkbox         = tui.Checkbox
	Switch           = tui.Switch
	RadioGroup       = tui.RadioGroup
	Select           = tui.Select
	Tabs             = tui.Tabs
	Tab              = tui.Tab
	Split            = tui.Split
	Divider          = tui.Divider
	Badge            = tui.Badge
	Toast            = tui.Toast
	ToastHost        = tui.ToastHost
	Tooltip          = tui.Tooltip
	Sparkline        = tui.Sparkline
	BarChart         = tui.BarChart
	Form             = tui.Form
	FormSubmit       = tui.FormSubmit
	FormCancel       = tui.FormCancel
	FieldError       = tui.FieldError
	FormSummary      = tui.FormSummary
	Input            = tui.Input
	Textarea         = tui.Textarea
	List             = tui.List
	RichList         = tui.RichList
	RichTable        = tui.RichTable
	Table            = tui.Table
	Tree             = tui.Tree
	RichTree         = tui.RichTree
	Viewport         = tui.Viewport
	VirtualList      = tui.VirtualList
	Filepicker       = tui.Filepicker
	Spinner          = tui.Spinner
	Progress         = tui.Progress
	Paginator        = tui.Paginator
	Timer            = tui.Timer
	Stopwatch        = tui.Stopwatch
	Help             = tui.Help
	HelpFromBindings = tui.HelpFromBindings
	Cursor           = tui.Cursor
	Custom           = tui.Custom
	If               = tui.If
	IfElse           = tui.IfElse
)

func Map[T any](items []T, fn func(index int, item T) *Node) []*Node {
	return tui.Map(items, fn)
}

func NewOSC52Clipboard(w io.Writer) *OSC52Clipboard {
	return tui.NewOSC52Clipboard(w)
}

func NewScreenRenderer(fn func(screen tcell.Screen, rt *Runtime, diagnostic string)) Renderer {
	return tui.RendererFunc(fn)
}
