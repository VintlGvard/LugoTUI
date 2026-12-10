package runtime

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestLuaMemoIsValidatedIdentityWithoutAliases(t *testing.T) {
	r, err := Load(`
local view = ui.text{id='label', text='original'}
local calls = 0
local function build() calls = calls + 1; return view end
assert(ui.memo('key', build) == view)
assert(ui.memo('key', build) == view and calls == 2)
return { view=ui.memo('key', build), actions={mutate=function() view.text='changed' end} }
`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := r.Action("mutate", nil); err != nil {
		t.Fatal(err)
	}
	if got := widgets.Str(r.Nodes["label"], "text", ""); got != "original" {
		t.Fatalf("Lua memo aliases owned props: %q", got)
	}
}

func TestLuaMemoRejectsInvalidArgumentsAndConversion(t *testing.T) {
	for _, tc := range []struct{ call, message string }{
		{`ui.memo(123, function() end)`, "memo key"},
		{`ui.memo('', function() end)`, "memo key"},
		{`ui.memo(string.rep('x',129), function() end)`, "memo key"},
		{`ui.memo('key', {})`, "function"},
		{`ui.memo('key', function() return 42 end)`, "table"},
		{`ui.memo('key', function() return ui.text{text=string.rep('x',1048576)} end)`, "exceeds"},
		{`ui.memo('key', function() local a=ui.box{}; a[1]=a; return a end)`, "tree depth exceeds"},
	} {
		t.Run(tc.call, func(t *testing.T) {
			source := tc.call + `; return {view=ui.text{text='unused invalid memo'}}`
			r, err := Load(source)
			if r != nil {
				r.Close()
			}
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("want %q in validation error, got %v", tc.message, err)
			}
		})
	}
}

func TestLuaMemoResultUsesNormalMountValidation(t *testing.T) {
	for _, tc := range []struct{ node, message string }{
		{`ui.text{width='invalid'}`, "width"},
		{`ui.button{id='b', on_click='missing'}`, "unknown action"},
	} {
		t.Run(tc.message, func(t *testing.T) {
			r, err := Load(`return {view=ui.memo('mounted', function() return ` + tc.node + ` end)}`)
			if r != nil {
				r.Close()
			}
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("want %q in mount error, got %v", tc.message, err)
			}
		})
	}
}
