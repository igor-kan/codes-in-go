package mod_range_coder_arith_go_d62

import "testing"

func Benchmark_RangeCoder(b *testing.B) {
	data := make([]byte, 512)
	for i := range data {
		data[i] = byte((i * 29) % 251)
	}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(len(EncodeRange(data)))
	}
	_ = sink
}
