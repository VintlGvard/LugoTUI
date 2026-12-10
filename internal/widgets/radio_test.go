package widgets

import (
	"strconv"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func BenchmarkRadioRetainedOptions(b *testing.B) {
	options := make([]core.ChoiceOption, 1024)
	for i := range options {
		options[i] = core.ChoiceOption{Value: strconv.Itoa(i), Label: "Параметр 界"}
	}
	n := RadioGroup("", options...)
	p := choiceOptions(n)
	if len(p.options) != len(options) {
		b.Fatal("missing options")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if choiceOptions(n).index("500") != 500 {
			b.Fatal("option identity changed")
		}
	}
}
