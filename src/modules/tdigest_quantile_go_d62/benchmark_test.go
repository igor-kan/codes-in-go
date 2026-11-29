package mod_tdigest_quantile_go_d62

import "testing"

func Benchmark_TDigest(b *testing.B) {
	d := NewTDigest(64)
	for i := 0; i < 2000; i++ {
		d.Add(float64((i*37)%997) / 3)
	}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		v := d.Quantile(0.5)
		sink += int64(v)
	}
	_ = sink
}
