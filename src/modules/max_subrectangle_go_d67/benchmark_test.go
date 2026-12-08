package mod_max_subrectangle_go_d67

import "testing"

func Benchmark_MaxSubrect(b *testing.B) {
	matrix := make([][]int64, 40)
	for r := range matrix {
		matrix[r] = make([]int64, 40)
		for c := range matrix[r] {
			matrix[r][c] = int64((r*17+c*31)%41) - 20
		}
	}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += MaxSumSubrectangle(matrix).Sum
	}
	_ = sink
}
