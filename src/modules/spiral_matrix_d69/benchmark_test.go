package mod_spiral_matrix_d69

import "testing"

func Benchmark_Spiral(b *testing.B) {
	matrix := make([][]int64, 32)
    for r := range matrix {
        matrix[r] = make([]int64, 32)
        for c := range matrix[r] {
            matrix[r][c] = int64(r*32 + c)
        }
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(len(SpiralTraverse(matrix).Order))
	}
	_ = sink
}
