package mod_dutch_flag_partition_go_d68

import "testing"

func Benchmark_DutchFlag(b *testing.B) {
	values := make([]int64, 400)
	for i := range values {
		values[i] = int64((i*29 + 5) % 17)
	}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		buf := append([]int64(nil), values...); sink += int64(DutchPartition(buf, 8).High)
	}
	_ = sink
}
