package mod_rabin_karp_roll_go_d68

import "testing"

func Benchmark_RabinKarp(b *testing.B) {
	raw := make([]byte, 256)
	for i := range raw {
		raw[i] = byte('a' + (i*7)%3)
	}
	hay := string(raw)
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(len(FindAllOccurrences(hay, "ab").Positions))
	}
	_ = sink
}
