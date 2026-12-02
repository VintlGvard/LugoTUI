package protocol

import "encoding/json"

func ReplyError(e error) []byte {
	return ReplyJSON(nil, Wrap(CodeValidationError, e))
}

func ReplyRevision(revision uint64) []byte {
	return ReplyJSON(map[string]any{"revision": revision}, nil)
}

func ReplyJSON(result any, e error) []byte {
	m := map[string]any{"ok": e == nil}
	if e != nil {
		m["error"] = e.Error()
		m["code"] = ErrorCode(e)
	} else {
		m["result"] = result
	}
	b, err := json.Marshal(m)
	if err != nil {
		return ReplyJSON(nil, Wrap(CodeInternalError, err))
	}
	return b
}
