package mod_gray_code_d69

import "testing"

func Benchmark_GrayCode(b *testing.B) {
	sequence := BuildGraySequence(12)
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(GrayDecode(sequence.Codes[42]))
	}
	_ = sink
}
