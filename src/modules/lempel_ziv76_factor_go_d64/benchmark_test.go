package mod_lempel_ziv76_factor_go_d64

import "testing"

func Benchmark_LZ76(b *testing.B) {
	texts := []string{"abababababab", "mississippi", "banana", "aabbaabb"}
    _ = texts
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(FactorLZ76(texts[i%len(texts)]).Complexity)
	}
	_ = sink
}
