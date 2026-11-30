package mod_pollard_rho_brent_factor_go_d63

import "testing"

func Benchmark_Pollard(b *testing.B) {
	n := uint64(1000000016000000063)
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		fs, _ := FactorU64(n); sink += int64(len(fs))
	}
	_ = sink
}
