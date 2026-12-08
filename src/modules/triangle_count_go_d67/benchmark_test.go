package mod_triangle_count_go_d67

import "testing"

func Benchmark_Triangle(b *testing.B) {
	nodes := 48
	edges := make([]GraphEdge, 0, nodes*(nodes-1)/2)
	for i := 0; i < nodes; i++ {
		for j := i + 1; j < nodes; j++ {
			edges = append(edges, GraphEdge{U: i, V: j})
		}
	}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += CountTriangles(nodes, edges).Total
	}
	_ = sink
}
