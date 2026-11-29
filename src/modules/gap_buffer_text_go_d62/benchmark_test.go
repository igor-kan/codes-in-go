package mod_gap_buffer_text_go_d62

import "testing"

func Benchmark_GapBuffer(b *testing.B) {
	g := NewGapBuffer(32)
	g.Insert("the quick brown fox jumps over the lazy dog")
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		g.MoveLeft(1)
		g.Insert("x")
		g.DeleteBack(1)
		g.MoveRight(1)
		sink += int64(g.Len())
	}
	_ = sink
}
