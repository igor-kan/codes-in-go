package mod_kcore_peeling_go_d65

import "testing"

func Benchmark_KCore(b *testing.B) {
	const n = 24
edges := make([]KCoreEdge, 0, n*(n-1)/2)
for i := 0; i < n; i++ {
    for j := i + 1; j < n; j++ {
        edges = append(edges, KCoreEdge{U: i, V: j})
    }
}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(KCoreDecomposition(n, edges).MaxCore)
	}
	_ = sink
}
