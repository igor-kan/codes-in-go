package mod_binary_gcd_go_d67

import "testing"

func Benchmark_BinaryGcd(b *testing.B) {
	pairs := [][2]int64{{123456789, 987654321}, {987654321, 123456789}, {1 << 40, 1 << 24}}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		for _, p := range pairs {
		sink += BinaryGCD(p[0], p[1])
	}
	}
	_ = sink
}
