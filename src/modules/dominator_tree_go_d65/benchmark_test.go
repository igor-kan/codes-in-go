package mod_dominator_tree_go_d65

import "testing"

func Benchmark_DomTree(b *testing.B) {
	edges := []DomEdge{
        {From: 0, To: 1}, {From: 0, To: 2}, {From: 1, To: 3},
        {From: 2, To: 3}, {From: 3, To: 4}, {From: 4, To: 1},
        {From: 4, To: 5}, {From: 5, To: 6}, {From: 6, To: 7},
        {From: 7, To: 4},
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		_ = Dominators(8, edges)
	}
	_ = sink
}
