package mod_critbit_tree_go_d62

import "testing"

func Benchmark_CritBit(b *testing.B) {
	tr := NewCritBitTree()
	for i := 0; i < 256; i++ {
		tr.Put(string([]byte{byte('a' + i%26), byte('a' + i/26), byte('a' + i%7)}), int64(i))
	}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		if v, ok := tr.Get("aaa"); ok {
			sink += v
		}
	}
	_ = sink
}
