package mod_duval_lyndon_factor_go_d63

import "testing"

func Benchmark_Duval(b *testing.B) {
	inputs := []string{"banana", "mississippi", "ababbab", "zyxwv"}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		for _, s := range inputs { sink += int64(len(LyndonFactorize(s))) }
	}
	_ = sink
}
