package runner

import (
	"bytes"
	"runtime"
	"strconv"
)

func CurrentGoroutineID() int64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	line := buf[:n]
	prefix := []byte("goroutine ")
	if !bytes.HasPrefix(line, prefix) {
		return 0
	}
	rest := line[len(prefix):]
	end := bytes.IndexByte(rest, ' ')
	if end <= 0 {
		return 0
	}
	id, err := strconv.ParseInt(string(rest[:end]), 10, 64)
	if err != nil {
		return 0
	}
	return id
}
