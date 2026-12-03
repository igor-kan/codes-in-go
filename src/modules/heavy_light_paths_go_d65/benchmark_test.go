package mod_heavy_light_paths_go_d65

import "testing"

func Benchmark_HLD(b *testing.B) {
	n := 64
edges := make([]HLEdge, 0, n-1)
values := make([]int64, n)
for i := 1; i < n; i++ {
    edges = append(edges, HLEdge{U: i - 1, V: i})
}
for i := range values {
    values[i] = int64(i + 1)
}
h := BuildHLD(n, edges, values)
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += h.PathSum(0, n-1) + h.SubtreeSum(0)
	}
	_ = sink
}
