package mod_max_product_subarray_d69

import "testing"

func Benchmark_MaxProduct(b *testing.B) {
	values := make([]int64, 256)
    for i := range values {
        values[i] = int64((i*7+3)%5) - 2
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += MaxProductSubarray(values)
	}
	_ = sink
}
