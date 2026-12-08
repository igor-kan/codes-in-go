package mod_grundy_subtraction_go_d67

import "testing"

func Benchmark_Grundy(b *testing.B) {
	limit := 400
	moves := []int{1, 2, 3, 5, 8}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(SubtractionGrundy(limit, moves).Values[limit])
	}
	_ = sink
}
