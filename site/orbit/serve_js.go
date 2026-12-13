package main

import (
	"encoding/json"
	"errors"
	"syscall/js"
)

func init() {
	serve = func() {
		var s *session
		call := js.FuncOf(func(_ js.Value, args []js.Value) any {
			op, value := args[0].String(), args[1]
			var err error
			switch {
			case op == "start" && s == nil && allowed(value.String()):
				s, err = start(sourceFor(value.String()))
			case s == nil:
				return ""
			case op == "resize":
				err = s.resize(value.Int())
			case op == "reload":
				err = s.reload(value.String())
			case op == "input":
				err = s.typeLog(value.String())
			default:
				err = errors.New("Unknown operation")
			}
			if s == nil {
				return ""
			}
			result := struct {
				frame
				Error string
			}{frame: s.frame()}
			if err != nil {
				result.Error = err.Error()
				if len(result.Error) > 180 {
					result.Error = result.Error[:180]
				}
			}
			b, e := json.Marshal(result)
			if e != nil || len(b) > 65536 {
				return ""
			}
			return string(b)
		})
		js.Global().Set("orbit", call)
		select {}
	}
}
