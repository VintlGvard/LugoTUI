package tui_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

const markdownBenchmarkUnit = "## Response\n\nUse **bold** and [help](https://example.org/help) in a long output with 世界 and 👩‍💻.\n\n" +
	"```go\nvar value = calculate(42)\n```\n\nname | value\n:--- | ---:\nexample | 42\n\n"

func BenchmarkMarkdownGeneration(b *testing.B) {
	for _, blocks := range []int{128, 256, 512} {
		source := strings.Repeat(markdownBenchmarkUnit, blocks)
		for _, chunk := range []int{16, 64, 256} {
			for _, mode := range []string{"append", "snapshot", "reparse"} {
				if mode == "reparse" && chunk != 64 {
					continue
				}
				b.Run(fmt.Sprintf("%s/%dB/%dB", mode, len(source), chunk), func(b *testing.B) {
					benchmarkMarkdownGeneration(b, source, chunk, mode)
				})
			}
		}
	}
}

func benchmarkMarkdownGeneration(b *testing.B, source string, chunk int, mode string) {
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	count := (len(source) + chunk - 1) / chunk
	for range b.N {
		var stream tui.MarkdownStream
		for start := 0; start < len(source); start += chunk {
			end := min(start+chunk, len(source))
			if mode == "reparse" {
				if _, err := tui.ParseMarkdown(source[:end]); err != nil {
					b.Fatal(err)
				}
				continue
			}
			if err := stream.Append(source[start:end]); err != nil {
				b.Fatal(err)
			}
			if mode == "snapshot" {
				if _, err := stream.Document(); err != nil {
					b.Fatal(err)
				}
			}
		}
		if mode != "reparse" {
			if err := stream.Finalize(); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*count), "ns/chunk")
}

func BenchmarkMarkdownWarmFrame(b *testing.B) {
	for _, blocks := range []int{128, 512, 2048} {
		b.Run(fmt.Sprintf("%d", blocks), func(b *testing.B) {
			var stream tui.MarkdownStream
			if err := stream.SetText(strings.Repeat(markdownBenchmarkUnit, blocks)); err != nil {
				b.Fatal(err)
			}
			doc, err := stream.Document()
			if err != nil {
				b.Fatal(err)
			}
			benchmarkViewportDraw(b, tui.RichView(doc).SoftWrap(true).StickyBottom(true))
		})
	}
}

func BenchmarkMarkdownPublishFrame(b *testing.B) {
	for _, blocks := range []int{128, 256, 512} {
		b.Run(fmt.Sprintf("%d", blocks), func(b *testing.B) {
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				b.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(80, 24)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				benchmarkMarkdownPublish(b, screen, blocks)
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*blocks), "ns/chunk")
		})
	}
}

func benchmarkMarkdownPublish(b *testing.B, screen tcell.Screen, blocks int) {
	rt, err := tui.LoadView(tui.RichView(tui.StyledDocument{}).SetID("md").SoftWrap(true).StickyBottom(true))
	if err != nil {
		b.Fatal(err)
	}
	defer rt.Close()
	var stream tui.MarkdownStream
	for range blocks {
		if err := stream.Append(markdownBenchmarkUnit); err != nil {
			b.Fatal(err)
		}
		doc, err := stream.Document()
		if err != nil {
			b.Fatal(err)
		}
		if err := rt.Patch("md", map[string]any{"document": doc}); err != nil {
			b.Fatal(err)
		}
		rt.Draw(screen, "")
	}
}

func BenchmarkMarkdownRetained(b *testing.B) {
	for _, blocks := range []int{128, 512, 2048} {
		b.Run(fmt.Sprintf("%d", blocks), func(b *testing.B) {
			var baseline, end runtime.MemStats
			source := strings.Repeat(markdownBenchmarkUnit, blocks)
			runtime.GC()
			runtime.ReadMemStats(&baseline)
			var stream tui.MarkdownStream
			for start := 0; start < len(source); start += 64 {
				if err := stream.Append(source[start:min(start+64, len(source))]); err != nil {
					b.Fatal(err)
				}
				if _, err := stream.Document(); err != nil {
					b.Fatal(err)
				}
			}
			if err := stream.Finalize(); err != nil {
				b.Fatal(err)
			}
			doc, err := stream.Document()
			if err != nil {
				b.Fatal(err)
			}
			runtime.GC()
			runtime.ReadMemStats(&end)
			b.ReportMetric(float64(int64(end.HeapAlloc)-int64(baseline.HeapAlloc)), "live-B")
			runtime.KeepAlive(stream)
			runtime.KeepAlive(doc)
			runtime.KeepAlive(source)
		})
	}
}
