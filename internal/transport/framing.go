package transport

import (
	"net"
	"time"
)

type frameReader struct {
	conn    net.Conn
	inFrame bool
}

func (f *frameReader) Read(p []byte) (int, error) {
	if !f.inFrame {
		_ = f.conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	} else {
		_ = f.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	}
	n, err := f.conn.Read(p)
	if n > 0 {
		f.inFrame = p[n-1] != '\n'
	}
	return n, err
}
