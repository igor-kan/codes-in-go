package mod_bron_kerbosch_cliques_go_d65

import "testing"

func Benchmark_BKClique(b *testing.B) {
	const n = 12
edges := make([]BKEdge, 0, n*(n-1)/2)
for i := 0; i < n; i++ {
    for j := i + 1; j < n; j++ {
        edges = append(edges, BKEdge{U: i, V: j})
    }
}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(MaximalCliques(n, edges).Count)
	}
	_ = sink
}
