package mod_ray_aabb_slab_go_d68

import "testing"

func Benchmark_RaySlab(b *testing.B) {
	origin := Vec3{X: -2, Y: 1.5, Z: 1.5}
	direction := Vec3{X: 1, Y: 0, Z: 0}
	boxMin := Vec3{X: 0, Y: 0, Z: 0}
	boxMax := Vec3{X: 4, Y: 3, Z: 3}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(IntersectRayBox(origin, direction, boxMin, boxMax).TMax)
	}
	_ = sink
}
