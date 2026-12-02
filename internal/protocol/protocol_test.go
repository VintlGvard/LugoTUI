package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type customCoder struct{}

func (customCoder) Error() string     { return "custom failure" }
func (customCoder) ErrorCode() string { return CodeLuaError }

func TestErrorCodeAndReplies(t *testing.T) {
	if ErrorCode(nil) != "" {
		t.Fatal("nil error should return empty code")
	}
	if got := ErrorCode(fmt.Errorf("wrap: %w", &core.NodeError{Err: errors.New("bad")})); got != CodeValidationError {
		t.Fatalf("NodeError code = %q", got)
	}
	if got := ErrorCode(customCoder{}); got != CodeLuaError {
		t.Fatalf("customCoder code = %q", got)
	}
	var failure map[string]any
	if err := json.Unmarshal(ReplyJSON(make(chan int), nil), &failure); err != nil {
		t.Fatal(err)
	}
	if failure["code"] != CodeInternalError {
		t.Fatalf("unexpected marshal failure reply: %v", failure)
	}
}

func TestStrictJSONAndSnapshot(t *testing.T) {
	if _, err := DecodeRequest([]byte(`{`)); ErrorCode(err) != CodeInvalidJSON {
		t.Fatalf("expected invalid_json, got %s", ErrorCode(err))
	}
	if _, err := DecodeRequest([]byte(`{} {}`)); ErrorCode(err) != CodeInvalidJSON {
		t.Fatalf("expected invalid_json for trailing JSON, got %s", ErrorCode(err))
	}
	if _, err := DecodeRequest([]byte(`{"method":"snapshot","extra":1}`)); ErrorCode(err) != CodeValidationError {
		t.Fatalf("expected validation_error for unknown field, got %s", ErrorCode(err))
	}
	b, err := EncodeSnapshot(3, true, "btn", nil)
	if err != nil {
		t.Fatal(err)
	}
	var snap SnapshotPayload
	if err := json.Unmarshal(b, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.ProtocolVersion != 1 || snap.Revision != 3 || !snap.LayoutValid || snap.Focus != "btn" {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
}
