package mod_biconnected_blocks_go_d65

import "testing"

func Benchmark_BiComp(b *testing.B) {
	edges := []BiEdge{
        {U: 0, V: 1}, {U: 1, V: 2}, {U: 2, V: 0},
        {U: 1, V: 3}, {U: 3, V: 4}, {U: 4, V: 1},
        {U: 4, V: 5}, {U: 5, V: 6}, {U: 6, V: 4},
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(len(BiconnectedComponents(7, edges).Blocks))
	}
	_ = sink
}
