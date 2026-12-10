package virtual

import (
	"math/rand"
	"testing"
)

func TestHeightIndexFixedBoundaries(t *testing.T) {
	index := newHeightIndex(50_000, 3, true)
	if len(index.sums) != 0 || index.total() != 150_000 || index.set(4, 9) {
		t.Fatalf("fixed index allocated or changed: %+v", index)
	}
	for _, tc := range []struct{ offset, row, start int }{{-1, 0, 0}, {2, 0, 0}, {3, 1, 3}, {150_000, 49_999, 149_997}} {
		row, start := index.locate(tc.offset)
		if row != tc.row || start != tc.start {
			t.Fatalf("locate(%d)=(%d,%d), want (%d,%d)", tc.offset, row, start, tc.row, tc.start)
		}
	}
	empty := newHeightIndex(0, 1, false)
	if row, start := empty.locate(50); row != -1 || start != 0 || empty.total() != 0 || empty.set(0, 1) {
		t.Fatalf("empty locate=(%d,%d), total=%d", row, start, empty.total())
	}
}

func TestHeightIndexMixedStress(t *testing.T) {
	const count, estimate = 50_000, 4
	index := newHeightIndex(count, estimate, false)
	heights := make([]int, count)
	for i := range heights {
		heights[i] = estimate
	}
	rng := rand.New(rand.NewSource(17))
	total := count * estimate
	for step := range 100_000 {
		i, height := rng.Intn(count), 1+rng.Intn(35)
		wantChanged := heights[i] != height
		total += height - heights[i]
		heights[i] = height
		if index.set(i, height) != wantChanged || index.total() != total {
			t.Fatalf("step %d: total=%d, want %d", step, index.total(), total)
		}
		offset := rng.Intn(total)
		row, start := index.locate(offset)
		if row < 0 || row >= count || start > offset || offset >= start+heights[row] || index.prefix(row) != start {
			t.Fatalf("step %d: locate(%d)=(%d,%d)", step, offset, row, start)
		}
		if step%101 == 0 {
			want := 0
			for j := range row {
				want += heights[j]
			}
			if start != want {
				t.Fatalf("step %d: prefix(%d)=%d, want %d", step, row, start, want)
			}
		}
	}
	if index.set(-1, 1) || index.set(count, 1) || index.set(0, 0) {
		t.Fatal("invalid update accepted")
	}
}

func BenchmarkHeightIndex50000(b *testing.B) {
	for _, tc := range []struct {
		name  string
		fixed bool
	}{{"variable", false}, {"fixed", true}} {
		b.Run(tc.name, func(b *testing.B) {
			index := newHeightIndex(50_000, 4, tc.fixed)
			b.ReportAllocs()
			for b.Loop() {
				for i := range 100_000 {
					index.set((i*7)%50_000, 1+i%11)
					_, _ = index.locate((i * 13) % index.total())
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/100_000, "ns/update+seek")
		})
	}
}
