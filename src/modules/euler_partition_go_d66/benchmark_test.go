package mod_euler_partition_go_d66

import "testing"

func Benchmark_Part(b *testing.B) {
	n := 250
    table := PartitionTableUpTo(n)
    distinct := DistinctPartitionTable(120)
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += table.Values[120] + distinct.Values[60]
	}
	_ = sink
}
