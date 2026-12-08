package mod_stirling_bell_go_d66

import "testing"

func Benchmark_Bell(b *testing.B) {
	depth := 18
    triangle := SecondKindTriangle(depth)
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += triangle.Rows[depth][9] + BellNumber(20)
	}
	_ = sink
}
