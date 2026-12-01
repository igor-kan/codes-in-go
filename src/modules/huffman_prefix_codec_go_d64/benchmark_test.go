package mod_huffman_prefix_codec_go_d64

import "testing"

func Benchmark_Huffman(b *testing.B) {
	freqs := map[byte]int64{'a': 45, 'b': 13, 'c': 12, 'd': 16, 'e': 9, 'f': 5}
    codec, _ := BuildHuffman(freqs)
    data := []byte("abcdefabcdef")
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		bits, _ := codec.Encode(data); sink += int64(len(bits))
	}
	_ = sink
}
