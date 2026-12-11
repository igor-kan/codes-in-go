package mod_extended_gcd_d69

import "testing"

func Benchmark_Bezout(b *testing.B) {
	pairs := [][2]int64{{123456, 7890}, {987654, -3210}, {111111, 222222}}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		for _, p := range pairs {
        sink += ExtendedGCD(p[0], p[1]).GCD
    }
	}
	_ = sink
}
