# Terminal capabilities and clipboard

The runner detects capabilities from the screen and environment. This is not a guarantee about the terminal, font, remote session or multiplexer actually displaying the UI. Test the weakest terminal you intend to support.

| Feature | Fallback to design for |
| --- | --- |
| Colors and styled text | The default renderer adapts RGB to the detected palette; `NO_COLOR` uses terminal default colors. Fancy underlines degrade to ordinary underline, unsupported hyperlinks keep their visible text, and synchronized output is used only when detected. Do not encode meaning only in color. Badges and diff markers keep a textual distinction. |
| Glyphs and cursor | `Border("ascii")` / `border_style = "ascii"` avoids box-drawing glyphs. Use readable labels as well as glyphs. The terminal may keep its default cursor shape; focus indication should not rely on the shape alone. |
| Keyboard, mouse and paste | Do not require modified Enter or hover. Use `Ctrl+J` for a composer newline, give shortcut actions a focusable button or menu entry, and make choices and split dividers usable with arrows. Terminal paste is possible only if the terminal sends text or bracketed-paste events. |
| Terminal handoff | `Program.Exec` and `Suspend` need a backend that can suspend and resume. Handle errors and leave an in-app alternative if handoff is optional. Verify exit and restore on the native backend. |

`WithMouse`, `WithPaste` and `WithFocusEvents` request runner input modes; support and key distinctions vary by backend. `WithPaste` enables terminal bracketed-paste reporting, not OS clipboard integration. `--check` and `tuitest.Pilot` are useful without a terminal, but a passing simulation or cross-build cannot establish native support.

> **Windows ConPTY input note:** In the tested Windows ConPTY input channel (`hInput`), 4-byte non-BMP Unicode characters (such as surrogate-pair emoji) are dropped before reaching `tcell` / `winTty`, whereas BMP wide CJK and Cyrillic characters pass through normally. Use `WithClipboard(NewSystemClipboard())` when full non-BMP paste round-trips are required on Windows.

## Clipboard

There are two ways paste reaches an editor: the terminal can send paste text directly, or an unconsumed `Ctrl+V` on a supported focused widget can read the configured `Clipboard`. In the managed runner, the second path reads off the owner and drops a stale result when the request, focus, modal scope or runtime generation no longer matches. A newer request, reload or shutdown can invalidate it. Custom backends should honor context cancellation with `ContextClipboard` and return promptly; the runner cannot forcibly stop a custom `Read` that ignores cancellation.

- **Default adapter:** `OSC52Clipboard` stores the last successful local write; `Read` does not ask the terminal for its clipboard or read the OS clipboard. The live unsandboxed runner writes OSC 52 via stderr; terminals and multiplexers can ignore it. A nil writer (the headless or sandbox default) uses memory only.
- **Opt-in system adapter:** `WithClipboard(NewSystemClipboard())` uses a local desktop helper if available: `wl-copy`/`wl-paste` (Wayland), `xclip` or `xsel` (X11), `pbcopy`/`pbpaste` (macOS), or `powershell.exe` (Windows; `clip.exe` is write-only fallback). The default timeout is 500 ms and the default payload limit is 1 MiB. No helper is required by the basic app. The system adapter rejects sandbox use before starting a helper.
- **Explicit fallback:** `NewCompositeClipboard` can try a fallback when its primary backend fails. The default write policy tries the primary then the fallback; `WriteBoth` and `WritePrimaryOnly` are explicit alternatives. Keep screen OSC 52 fallback off unless you intend to export data to the terminal (`AllowScreenOSC52`). Treat missing or write-only helpers as unavailable for reads; offer the terminal's own paste gesture rather than assuming `Ctrl+V` always works.

With the default reserved keys, Ctrl+C quits the managed app. Choose `AppReservedKeys()` to make it available to editors and selectable text. Copy-on-select is opt-in; password and hidden-echo editors do not copy or cut their values. Echo masking is not a secrecy boundary for model bindings or action payloads.

Only trusted Go hosts choose clipboard adapters. A Lua action can use its configured adapter: `ui.clipboard_get()` may read it synchronously, and `ui.clipboard_set(text)` stages the last write for after commit. A read can see that staged value. Initialization and reactive rendering cannot read the host clipboard. Do not give untrusted Lua a system clipboard, privileged host actions, or an IPC socket. [Linux process isolation](sandbox.md) disables external clipboard backends and OSC 52 output; it does not isolate the user from the text they paste themselves.
