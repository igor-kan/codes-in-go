package mod_andrew_monotone_hull_go_d64

import "testing"

func Benchmark_Hull(b *testing.B) {
	points := make([]HullPoint, 256)
    for i := range points {
        points[i] = HullPoint{X: int64((i*37)%101 - 50), Y: int64((i*53)%97 - 48)}
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(len(ConvexHull(points)))
	}
	_ = sink
}
