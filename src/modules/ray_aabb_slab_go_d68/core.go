package mod_ray_aabb_slab_go_d68

import "math"

func IntersectRayBox(origin Vec3, direction Vec3, boxMin Vec3, boxMax Vec3) RayHit {
	hit := RayHit{Hit: true, TMin: math.Inf(-1), TMax: math.Inf(1)}
	axes := [3][4]float64{
		{origin.X, direction.X, boxMin.X, boxMax.X},
		{origin.Y, direction.Y, boxMin.Y, boxMax.Y},
		{origin.Z, direction.Z, boxMin.Z, boxMax.Z},
	}
	for _, axis := range axes {
		o := axis[0]
		d := axis[1]
		lo := axis[2]
		hi := axis[3]
		if lo > hi {
			lo, hi = hi, lo
		}
		if d == 0 {
			if o < lo || o > hi {
				return RayHit{Hit: false, TMin: 0, TMax: 0}
			}
			continue
		}
		t1 := (lo - o) / d
		t2 := (hi - o) / d
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > hit.TMin {
			hit.TMin = t1
		}
		if t2 < hit.TMax {
			hit.TMax = t2
		}
		if hit.TMin > hit.TMax {
			return RayHit{Hit: false, TMin: 0, TMax: 0}
		}
	}
	if hit.TMax < 0 {
		hit.Hit = false
	}
	return hit
}
