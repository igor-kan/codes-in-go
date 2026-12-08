package mod_sutherland_hodgman_go_d67

import "testing"

func Benchmark_Sutherland(b *testing.B) {
	polygon := []PolyPoint{{-20, -20}, {120, -20}, {120, 120}, {-20, 120}}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		if res := ClipPolygon(polygon, 10, 10, 90, 90); res.Inside {
		sink += int64(len(res.Vertices))
	}
	}
	_ = sink
}
