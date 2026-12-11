package runtime

import (
	"errors"
	"regexp/syntax"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestNodeDiagnosticPathAndSuggestion(t *testing.T) {
	root := widgets.Column(widgets.Modal("connect", "Connect", widgets.Input("secret").SetID("key").Echo("password").Prop("placeholdr", "private-input-value")))
	_, err := LoadViewFunc(func(*Runtime) *widgets.Node { return root }, nil, nil, false)
	var detail *core.NodeError
	if !errors.As(err, &detail) || detail.Property != "placeholdr" || errors.Unwrap(detail) == nil || protocol.ErrorCode(err) != protocol.CodeValidationError {
		t.Fatalf("validation error kind/property/cause changed: %v", err)
	}
	for _, want := range []string{"root > modal#connect > input#key", `did you mean "placeholder"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "private-input-value") {
		t.Fatalf("property value leaked: %v", err)
	}
}

func TestLuaOperationDiagnosticUsesRealSourceAndRedactsValues(t *testing.T) {
	r, err := LoadNamed(`local ui = require('ui')
return { view=ui.column{ui.panel{id='connect',modal=true,ui.input{id='key',bind='secret',echo='password'}}}, actions={
    change=function()
        ui.patch('key',{text='private-input-value'})
        ui.patch('key',{validation_pattern='[private-invalid-pattern'})
    end,
    replace=function()
        ui.replace('key',ui.input{id='key',bind='secret',echo='password',widht=8})
    end,
} }`, "/private-directory/connect.lua")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	for _, tc := range []struct{ action, line, op, reason string }{
		{"change", "connect.lua:5", "operations[2]", "invalid validation_pattern"},
		{"replace", "connect.lua:8", "operations[1]", `did you mean "width"`},
	} {
		before := r.Revision
		err := r.Action(tc.action, nil)
		var detail *core.NodeError
		if !errors.As(err, &detail) || protocol.ErrorCode(err) != protocol.CodeValidationError || r.Revision != before {
			t.Fatalf("%s changed error kind or committed: %v", tc.action, err)
		}
		var regexErr *syntax.Error
		if tc.action == "change" && !errors.As(err, &regexErr) {
			t.Fatalf("regexp cause is not available to the Go caller: %v", err)
		}
		for _, want := range []string{tc.line, tc.op, tc.reason, "root > modal#connect > input#key"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("missing %q in %v", want, err)
			}
		}
		if strings.Contains(err.Error(), "private-") {
			t.Errorf("diagnostic leaked raw value or file directory: %v", err)
		}
	}
}
