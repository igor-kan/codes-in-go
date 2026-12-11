package mod_next_permutation_d69

import "testing"

func Benchmark_NextPerm(b *testing.B) {
	values := make([]int64, 8)
    for i := range values {
        values[i] = int64((i * 5) % 8)
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(NextPermutation(values).Values[0])
	}
	_ = sink
}
