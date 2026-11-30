package mod_sliding_median_fenwick_go_d63

import "testing"

func Benchmark_SlideMed(b *testing.B) {
	seq := make([]int64, 512); for i := range seq { seq[i] = int64((i*48271)%9973 - 4986) }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		med, _ := SlidingWindowMedians(seq, 31); sink += int64(len(med))
	}
	_ = sink
}
