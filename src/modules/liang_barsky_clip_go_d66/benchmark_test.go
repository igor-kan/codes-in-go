package mod_liang_barsky_clip_go_d66

import "testing"

func Benchmark_Lb(b *testing.B) {
	xmin := 0.0
    ymin := 0.0
    xmax := 100.0
    ymax := 100.0
    segments := make([][4]float64, 0, 64)
    for i := 0; i < 64; i++ {
        t := float64(i)
        segments = append(segments, [4]float64{-20 + t, -30 + t*0.5, 140 - t, 160 - t*0.25})
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		s := segments[i%64]
    if clipped, ok := LiangBarskyClip(xmin, ymin, xmax, ymax, ClipPoint{s[0], s[1]}, ClipPoint{s[2], s[3]}); ok {
        sink += int64(clipped.Start.X + clipped.End.Y)
    }
	}
	_ = sink
}
