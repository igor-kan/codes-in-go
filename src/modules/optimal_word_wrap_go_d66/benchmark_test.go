package mod_optimal_word_wrap_go_d66

import "testing"

func Benchmark_Wrap(b *testing.B) {
	lengths := make([]int64, 120)
    for i := range lengths {
        lengths[i] = int64(1 + i%7)
    }
    width := int64(24)
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += OptimalWordWrap(lengths, width).Cost
	}
	_ = sink
}
