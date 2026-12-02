package protocol

import (
	"errors"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

const (
	CodeInvalidJSON       = "invalid_json"
	CodeUnknownCommand    = "unknown_command"
	CodeValidationError   = "validation_error"
	CodeRevisionConflict  = "revision_conflict"
	CodeLuaError          = "lua_error"
	CodeTaskLimitExceeded = "task_limit_exceeded"
	CodeInternalError     = "internal_error"
)

type ProtocolError struct {
	Code string
	Err  error
}

func (e *ProtocolError) Error() string { return e.Err.Error() }
func (e *ProtocolError) Unwrap() error { return e.Err }

type ErrorCoder interface {
	ErrorCode() string
}

func ErrorCode(err error) string {
	if err == nil {
		return ""
	}
	var coded *ProtocolError
	if errors.As(err, &coded) {
		return coded.Code
	}
	var coder ErrorCoder
	if errors.As(err, &coder) {
		return coder.ErrorCode()
	}
	var node *core.NodeError
	if errors.As(err, &node) {
		return CodeValidationError
	}
	return CodeInternalError
}

func Wrap(code string, err error) error {
	if err == nil {
		return nil
	}
	var coded *ProtocolError
	if errors.As(err, &coded) || ErrorCode(err) != CodeInternalError {
		return err
	}
	return &ProtocolError{Code: code, Err: err}
}
