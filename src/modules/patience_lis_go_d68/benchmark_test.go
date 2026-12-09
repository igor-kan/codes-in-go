package mod_patience_lis_go_d68

import "testing"

func Benchmark_PatienceLis(b *testing.B) {
	values := make([]int64, 256)
	for i := range values {
		values[i] = int64((i*53 + 17) % 97)
	}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(LongestIncreasingSubsequence(values).Length)
	}
	_ = sink
}
