package mod_reed_solomon_erasures_go_d66

import "testing"

func Benchmark_Rs(b *testing.B) {
	layout := RsLayout{N: 12, K: 8}
    message := make([]uint8, 8)
    for i := range message {
        message[i] = uint8(i*17 + 3)
    }
    code := RsEncode(layout, message)
    erased := []bool{false, true, false, true, false, false, false, false, false, false, false, false}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		if recovered, ok := RsDecode(layout, code, erased); ok {
        sink += int64(recovered[0]) + int64(recovered[6])
    }
	}
	_ = sink
}
