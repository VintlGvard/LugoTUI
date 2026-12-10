package widgets

import (
	"strconv"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func BenchmarkSelectRetainedItems(b *testing.B) {
	options := make([]core.ChoiceOption, 1024)
	for i := range options {
		options[i] = core.ChoiceOption{Value: strconv.Itoa(i), Label: "Выбор 界"}
	}
	n := Select("", options...)
	items := SelectItems(n)
	if len(items) != len(options) {
		b.Fatal("missing options")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if &SelectItems(n)[0] != &items[0] {
			b.Fatal("items were rebuilt")
		}
	}
}
