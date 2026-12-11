package core

import (
	"net/url"
	"unicode"
	"unicode/utf8"
)

func SafeHyperlink(raw string) bool {
	if raw == "" || ValidateStyleURL(raw) != nil || !utf8.ValidString(raw) {
		return false
	}
	for _, r := range raw {
		if r == '\\' || unicode.IsSpace(r) || IsTerminalControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return false
		}
	}
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Opaque == "" && u.User == nil && u.Hostname() != ""
}
