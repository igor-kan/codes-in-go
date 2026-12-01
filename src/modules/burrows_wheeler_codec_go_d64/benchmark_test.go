package mod_burrows_wheeler_codec_go_d64

import "testing"

func Benchmark_BWT(b *testing.B) {
	texts := [][]byte{[]byte("mississippi"), []byte("abracadabra"), []byte("banana")}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		payload := BWTTransform(texts[i%len(texts)]); sink += int64(len(payload.Last))
	}
	_ = sink
}
