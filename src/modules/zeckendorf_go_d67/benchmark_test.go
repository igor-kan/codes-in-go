package mod_zeckendorf_go_d67

import "testing"

func Benchmark_Zeckendorf(b *testing.B) {
	queries := []int64{1000, 123456, 987654321, 4503599627370496}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		for _, q := range queries {
		sink += ZeckendorfRepresent(q).Total
	}
	}
	_ = sink
}
