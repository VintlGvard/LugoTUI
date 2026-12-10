package tuitest

import (
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

type config struct {
	width          int
	height         int
	clock          *tui.VirtualClock
	view           *tui.Node
	viewFunc       tui.ViewFunc
	source         string
	appFile        string
	initialData    map[string]any
	actions        map[string]tui.ActionHandler
	allowHost      bool
	onEvent        func(*tui.Runtime, tui.HostEvent) error
	theme          tui.Theme
	clipboard      tui.Clipboard
	leaderKey      string
	leaderTimeout  time.Duration
	keyBindings    []tui.KeyBinding
	reservedKeys   *tui.ReservedKeys
	copyOnSelect   *bool
	title          string
	fps            int
	mouse          *bool
	paste          *bool
	altScreen      *bool
	inline         bool
	inlineHeight   int
	programOpts    []tui.Option
	programFactory func(harnessOpts ...tui.Option) *tui.Program
}

type Option func(*config)

func WithSize(w, h int) Option {
	return func(c *config) {
		c.width = w
		c.height = h
	}
}

func WithClock(clock *tui.VirtualClock) Option {
	return func(c *config) { c.clock = clock }
}

func WithView(root *tui.Node) Option {
	return func(c *config) { c.view = root }
}

func WithViewFunc(fn tui.ViewFunc) Option {
	return func(c *config) { c.viewFunc = fn }
}

func WithSource(luaSource string) Option {
	return func(c *config) { c.source = luaSource }
}

func WithAppFile(path string) Option {
	return func(c *config) { c.appFile = path }
}

func WithInitialData(data map[string]any) Option {
	return func(c *config) {
		if c.initialData == nil {
			c.initialData = make(map[string]any, len(data))
		}
		for k, v := range data {
			c.initialData[k] = v
		}
	}
}

func WithState(key string, val any) Option {
	return func(c *config) {
		if c.initialData == nil {
			c.initialData = map[string]any{}
		}
		c.initialData[key] = val
	}
}

func WithAction(name string, fn tui.ActionHandler) Option {
	return func(c *config) {
		if c.actions == nil {
			c.actions = map[string]tui.ActionHandler{}
		}
		c.actions[name] = fn
	}
}

func WithHandlers(handlers map[string]tui.ActionHandler) Option {
	return func(c *config) {
		if len(handlers) == 0 {
			return
		}
		if c.actions == nil {
			c.actions = make(map[string]tui.ActionHandler, len(handlers))
		}
		for name, fn := range handlers {
			c.actions[name] = fn
		}
	}
}

func WithOnEvent(fn func(*tui.Runtime, tui.HostEvent) error) Option {
	return func(c *config) { c.onEvent = fn }
}

func WithTheme(theme tui.Theme) Option {
	return func(c *config) { c.theme = theme }
}

func WithClipboard(clipboard tui.Clipboard) Option {
	return func(c *config) { c.clipboard = clipboard }
}

func WithLeader(key string, timeout time.Duration) Option {
	return func(c *config) {
		c.leaderKey = key
		c.leaderTimeout = timeout
	}
}

func WithKeyBindings(bindings ...tui.KeyBinding) Option {
	return func(c *config) {
		c.keyBindings = append(c.keyBindings, bindings...)
	}
}

func WithReservedKeys(keys tui.ReservedKeys) Option {
	return func(c *config) { c.reservedKeys = &keys }
}

func WithCopyOnSelect(enabled bool) Option {
	return func(c *config) {
		v := enabled
		c.copyOnSelect = &v
	}
}

func WithTitle(title string) Option {
	return func(c *config) { c.title = title }
}

func WithFPS(fps int) Option {
	return func(c *config) { c.fps = fps }
}

func WithMouse(enabled bool) Option {
	return func(c *config) {
		v := enabled
		c.mouse = &v
	}
}

func WithPaste(enabled bool) Option {
	return func(c *config) {
		v := enabled
		c.paste = &v
	}
}

func WithAltScreen(enabled bool) Option {
	return func(c *config) {
		v := enabled
		c.altScreen = &v
		if enabled {
			c.inline = false
		}
	}
}

func WithInline(height int) Option {
	return func(c *config) {
		c.inline = true
		c.inlineHeight = height
		v := false
		c.altScreen = &v
	}
}

func WithProgramOption(opts ...tui.Option) Option {
	return func(c *config) {
		c.programOpts = append(c.programOpts, opts...)
	}
}

func WithProgramFactory(fn func(harnessOpts ...tui.Option) *tui.Program) Option {
	return func(c *config) { c.programFactory = fn }
}
