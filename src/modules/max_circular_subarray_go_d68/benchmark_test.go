package mod_max_circular_subarray_go_d68

import "testing"

func Benchmark_CircularSum(b *testing.B) {
	values := []int64{7, -4, 7, -4, 7, -4, 7, -4, 7, -4, 7, -4}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += MaxCircularSubarray(values).Value
	}
	_ = sink
}
