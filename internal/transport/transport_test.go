package transport

import (
	"net"
	"testing"
)

func TestFrameReaderTracksIncompleteFrames(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	fr := &frameReader{conn: c1}
	go func() {
		_, _ = c2.Write([]byte("{\"a\":1}\n{\"b\":"))
	}()
	buf := make([]byte, 64)
	if _, err := fr.Read(buf); err != nil {
		t.Fatal(err)
	}
	if !fr.inFrame {
		t.Fatal("expected inFrame=true when buffer ends with incomplete second frame")
	}

	go func() {
		_, _ = c2.Write([]byte("2}\n"))
	}()
	if _, err := fr.Read(buf); err != nil {
		t.Fatal(err)
	}
	if fr.inFrame {
		t.Fatal("expected inFrame=false when read ends with newline")
	}
}
