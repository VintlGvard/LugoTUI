package runner

import (
	"errors"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func Sandbox(options Options) error {
	if options.IPCDebug {
		return errDebugIPCSandbox
	}
	if options.DevTools {
		return errors.New("DevTools are unavailable in the process sandbox")
	}
	if options.LuaFS != nil || options.LuaRoot != nil {
		return errors.New("process sandbox cannot serialize a Lua filesystem")
	}
	if len(options.Slots) > 0 {
		return errors.New("sandbox cannot serialize Go slot builders")
	}
	if options.OnEvent != nil || options.ReservedKeys != nil || options.Theme != (core.Theme{}) {
		return errors.New("sandbox cannot serialize OnEvent, ReservedKeys, or Theme options")
	}
	if options.Renderer != nil || options.InputFilter != nil || options.CommandGuard != nil || len(options.Middlewares) > 0 || len(options.StateObservers) > 0 || options.Clipboard != nil {
		return errors.New("sandbox cannot serialize custom hooks, middlewares, or interfaces")
	}
	if options.Control != nil || options.RenderWake != nil || options.OwnerGID != nil {
		return errors.New("sandbox cannot serialize Program control channel")
	}
	if options.Source != "" || options.View != nil || options.ViewFunc != nil || len(options.InitialData) > 0 || len(options.GoActions) > 0 || options.AllowHostActions || options.Inline || options.InlineHeight != 0 || options.AltScreen != nil || options.Mouse != nil || options.BracketedPaste != nil || options.FocusEvents != nil || options.Title != "" || options.CopyOnSelect || options.OnFocus != nil || options.FPS != 0 || options.Screen != nil || options.OnReady != nil || options.DisablePanicRecovery || options.LeaderKey != "" || options.LeaderTimeout != 0 || options.Clock != nil || len(options.KeyBindings) > 0 {
		return errors.New("sandbox cannot serialize inline source, views, state, Go actions, or terminal options")
	}
	return runPlatformSandbox(options)
}
