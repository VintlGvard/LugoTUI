package tuitest

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestSoak60s(t *testing.T) {
	if os.Getenv("LUGOTUI_SOAK") == "" {
		t.Skip("set LUGOTUI_SOAK=1 to run 60-second soak test")
	}

	duration := 60 * time.Second
	if raw := os.Getenv("LUGOTUI_SOAK_DURATION"); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil || parsed <= 0 {
			t.Fatalf("invalid LUGOTUI_SOAK_DURATION=%q: %v", raw, err)
		}
		duration = parsed
	}

	runtime.GC()
	debug.FreeOSMemory()
	initialGoroutines := runtime.NumGoroutine()

	clip := &fakeTestClipboard{}
	var stream tui.MarkdownStream
	var doc atomic.Pointer[tui.StyledDocument]
	emptyDoc := tui.StyledDocument{}
	doc.Store(&emptyDoc)

	p := New(
		t,
		WithSize(100, 28),
		WithClipboard(clip),
		WithReservedKeys(tui.AppReservedKeys()),
		WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			current := doc.Load()
			children := []*tui.Node{
				tui.RichView(*current).SetID("stream").SoftWrap(true).StickyBottom(true).Grow(1),
				tui.Textarea("draft", "Type...").SetID("composer").Height(3),
			}
			if rt.Bool("modal_open") {
				children = append(children, tui.Dialog("confirm", "Confirm", tui.Text("Proceed?"),
					tui.Button("OK", "close_modal").SetID("confirm_ok"),
					tui.Button("Cancel", "close_modal").SetID("confirm_cancel"),
				))
			}
			return tui.Column(children...).SetID("root")
		}),
		WithAction("append_chunk", func(rt *tui.Runtime, ev any) error {
			m, _ := ev.(map[string]any)
			chunk, _ := m["chunk"].(string)
			if reset, _ := m["reset"].(bool); reset {
				_ = stream.SetText("")
			} else if chunk != "" {
				if err := stream.Append(chunk); err != nil {
					return err
				}
			}
			width, _ := m["width"].(int)
			if width <= 0 {
				width = 96
			}
			d, err := stream.Document(tui.MarkdownOptions{Width: width})
			if err != nil {
				return err
			}
			doc.Store(&d)
			return rt.Set("chunk_seq", rt.Int("chunk_seq")+1)
		}),
		WithAction("open_modal", func(rt *tui.Runtime, _ any) error {
			return rt.Set("modal_open", true)
		}),
		WithAction("close_modal", func(rt *tui.Runtime, _ any) error {
			return rt.Set("modal_open", false)
		}),
		WithAction("copy_last", func(_ *tui.Runtime, _ any) error {
			return clip.Write(doc.Load().PlainText())
		}),
	)
	p.Click("composer")
	p.AssertFocus("composer")

	sendChunk := func(idx int, reset bool) {
		chunk := fmt.Sprintf("## Entry %d\nStreaming **chunk** `item-%d` with 界 and [ref](https://example.org/%d).\n\n", idx, idx, idx)
		w, _ := p.Size()
		if err := p.Program().Send("append_chunk", map[string]any{
			"chunk": chunk,
			"width": max(20, w-4),
			"reset": reset,
		}); err != nil {
			t.Fatalf("append_chunk %d failed: %v", idx, err)
		}
		p.Drain()
	}

	for i := range 90 {
		sendChunk(i, i > 0 && i%300 == 0)
	}
	runtime.GC()
	var warmMem runtime.MemStats
	runtime.ReadMemStats(&warmMem)
	warmGoroutines := runtime.NumGoroutine()
	t.Logf("warmup: goroutines=%d heap_alloc=%d heap_inuse=%d heap_objects=%d draws=%d",
		warmGoroutines, warmMem.HeapAlloc, warmMem.HeapInuse, warmMem.HeapObjects, p.drawCount.Load())

	const chunkInterval = 22 * time.Millisecond
	started := time.Now()
	nextReport := started.Add(15 * time.Second)
	sizes := [][2]int{{100, 28}, {48, 16}, {120, 36}, {80, 24}}
	seq := 90
	resizes := 0
	modals := 0
	copies := 0
	idleWindows := 0

	for time.Since(started) < duration {
		cycleStart := time.Now()
		sendChunk(seq, seq%300 == 0)
		seq++

		switch seq % 90 {
		case 15:
			sz := sizes[resizes%len(sizes)]
			p.Resize(sz[0], sz[1])
			resizes++
		case 30:
			if err := p.Program().Send("open_modal", nil); err != nil {
				t.Fatalf("open_modal failed: %v", err)
			}
			p.Drain()
			p.AssertFocus("confirm_ok")
			p.Press("Escape")
			p.AssertFocus("composer")
			modals++
		case 45:
			if err := p.Program().Send("copy_last", nil); err != nil {
				t.Fatalf("copy_last failed: %v", err)
			}
			p.Drain()
			got, err := clip.Read()
			if err != nil || !strings.Contains(got, "Entry") {
				t.Fatalf("clipboard copy mismatch: err=%v len=%d", err, len(got))
			}
			p.Paste("x")
			copies++
		}

		if time.Now().After(nextReport) {
			drawsBeforeIdle := p.drawCount.Load()
			idleEnd := time.Now().Add(1500 * time.Millisecond)
			for time.Now().Before(idleEnd) {
				runtime.Gosched()
			}
			drawsDuringIdle := p.drawCount.Load() - drawsBeforeIdle
			if drawsDuringIdle != 0 {
				t.Fatalf("expected 0 draws during idle window, got %d", drawsDuringIdle)
			}
			idleWindows++
			sendChunk(seq, false)
			seq++
			if p.drawCount.Load() <= drawsBeforeIdle {
				t.Fatalf("resume after idle did not trigger draw")
			}
			var midMem runtime.MemStats
			runtime.ReadMemStats(&midMem)
			t.Logf("sample elapsed=%.1fs chunks=%d resizes=%d modals=%d copies=%d goroutines=%d heap_alloc=%d draws=%d",
				time.Since(started).Seconds(), seq-90, resizes, modals, copies, runtime.NumGoroutine(), midMem.HeapAlloc, p.drawCount.Load())
			nextReport = time.Now().Add(15 * time.Second)
		}

		if elapsed := time.Since(cycleStart); elapsed < chunkInterval {
			time.Sleep(chunkInterval - elapsed)
		}
	}

	runtime.GC()
	var endMem runtime.MemStats
	runtime.ReadMemStats(&endMem)
	endGoroutines := runtime.NumGoroutine()
	totalDraws := p.drawCount.Load()

	p.Close()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > initialGoroutines && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	runtime.GC()
	afterCloseGoroutines := runtime.NumGoroutine()

	t.Logf("complete: chunks=%d resizes=%d modals=%d copies=%d idle_windows=%d draws=%d",
		seq-90, resizes, modals, copies, idleWindows, totalDraws)
	t.Logf("resources: goroutines initial=%d warm=%d end=%d closed=%d; heap_alloc warm=%d end=%d; heap_inuse warm=%d end=%d",
		initialGoroutines, warmGoroutines, endGoroutines, afterCloseGoroutines,
		warmMem.HeapAlloc, endMem.HeapAlloc, warmMem.HeapInuse, endMem.HeapInuse)

	if endGoroutines > warmGoroutines+4 {
		t.Fatalf("goroutine growth during soak: warm=%d end=%d", warmGoroutines, endGoroutines)
	}
	if afterCloseGoroutines > initialGoroutines+1 {
		t.Fatalf("goroutine leak after close: initial=%d closed=%d", initialGoroutines, afterCloseGoroutines)
	}
	if endMem.HeapAlloc > warmMem.HeapAlloc*3+8<<20 {
		t.Fatalf("unbounded heap growth: warm=%d end=%d", warmMem.HeapAlloc, endMem.HeapAlloc)
	}
}
