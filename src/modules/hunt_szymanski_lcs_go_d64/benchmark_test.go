package mod_hunt_szymanski_lcs_go_d64

import "testing"

func Benchmark_Hunt(b *testing.B) {
	a := make([]int64, 128)
    right := make([]int64, 96)
    for i := range a {
        a[i] = int64((i * 7) % 11)
    }
    for i := range right {
        right[i] = int64((i * 5) % 13)
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(LongestCommonSubsequence(a, right).Length)
	}
	_ = sink
}
