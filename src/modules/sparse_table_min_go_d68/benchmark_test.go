package mod_sparse_table_min_go_d68

import "testing"

func Benchmark_SparseMin(b *testing.B) {
	values := make([]int64, 512)
	for i := range values {
		values[i] = int64((i*131 + 29) % 1009)
	}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		table := BuildSparseTable(values); sink += table.Min(0, len(values)-1)
	}
	_ = sink
}
