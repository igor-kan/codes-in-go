package mod_karp_min_mean_cycle_go_d63

import "testing"

func Benchmark_KarpMMC(b *testing.B) {
	g := NewKarpGraph(8); for i := 0; i < 8; i++ { _ = g.AddEdge(i, (i+1)%8, float64(i%3)+1) }; _ = g.AddEdge(0, 4, 100)
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		r := g.MinMeanCycle(); if r.Found { sink += int64(r.Mean) + 1 }
	}
	_ = sink
}
