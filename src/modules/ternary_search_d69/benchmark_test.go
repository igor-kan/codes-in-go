package mod_ternary_search_d69

import "testing"

func Benchmark_Ternary(b *testing.B) {
	values := make([]int64, 512)
    peak := 300
    values[peak] = 100000
    for i := peak - 1; i >= 0; i-- {
        values[i] = values[i+1] - 1
    }
    for i := peak + 1; i < len(values); i++ {
        values[i] = values[i-1] - 1
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(TernarySearchMax(values).Index)
	}
	_ = sink
}
