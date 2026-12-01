package mod_golomb_ruler_branch_go_d64

import "testing"

func Benchmark_Golomb(b *testing.B) {
	_ = OptimalGolomb
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		ruler, _ := OptimalGolomb(5); sink += ruler.Length
	}
	_ = sink
}
