package transport

import (
	"bufio"
	"net"
	"sync"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type AgentRequest struct {
	Data  []byte
	Reply chan []byte
}

func ServeAgent(path string, requests chan<- AgentRequest, done <-chan struct{}) (func(), error) {
	listener, e := listenAgent(path)
	if e != nil {
		return nil, e
	}
	slots := make(chan struct{}, 4)
	var wg sync.WaitGroup
	var once sync.Once
	stopped := make(chan struct{})
	var mu sync.Mutex
	connections := map[net.Conn]struct{}{}
	shutdown := func() {
		once.Do(func() {
			mu.Lock()
			defer mu.Unlock()
			close(stopped)
			listener.Close()
			for conn := range connections {
				conn.Close()
			}
		})
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		select {
		case <-done:
			shutdown()
		case <-stopped:
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			conn, e := listener.Accept()
			if e != nil {
				return
			}
			select {
			case slots <- struct{}{}:
			case <-stopped:
				conn.Close()
				return
			case <-done:
				conn.Close()
				return
			default:
				_ = conn.SetWriteDeadline(time.Now().Add(200 * time.Millisecond))
				_, _ = conn.Write([]byte(`{"ok":false,"code":"busy","error":"agent connection limit reached"}` + "\n"))
				conn.Close()
				continue
			}
			mu.Lock()
			select {
			case <-stopped:
				mu.Unlock()
				conn.Close()
				<-slots
				return
			default:
			}
			connections[conn] = struct{}{}
			mu.Unlock()
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					mu.Lock()
					delete(connections, conn)
					mu.Unlock()
				}()
				defer func() { <-slots }()
				defer conn.Close()
				scanner := bufio.NewScanner(&frameReader{conn: conn})
				scanner.Buffer(make([]byte, 4096), core.MaxText+3)
				for {
					if !scanner.Scan() || len(scanner.Bytes()) > core.MaxText {
						return
					}
					request := AgentRequest{append([]byte(nil), scanner.Bytes()...), make(chan []byte, 1)}
					select {
					case requests <- request:
					case <-stopped:
						return
					case <-done:
						return
					}
					select {
					case reply := <-request.Reply:
						conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
						buffers := net.Buffers{reply, []byte{'\n'}}
						if _, err := buffers.WriteTo(conn); err != nil {
							return
						}
					case <-stopped:
						return
					case <-done:
						return
					}
				}
			}()
		}
	}()
	return func() { shutdown(); wg.Wait() }, nil
}
