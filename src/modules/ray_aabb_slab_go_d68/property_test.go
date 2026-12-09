package mod_ray_aabb_slab_go_d68

import "testing"

func TestProp_RaySlab(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	insidePoint := func(p Vec3, lo Vec3, hi Vec3) bool {
		return p.X >= lo.X-1e-9 && p.X <= hi.X+1e-9 &&
			p.Y >= lo.Y-1e-9 && p.Y <= hi.Y+1e-9 &&
			p.Z >= lo.Z-1e-9 && p.Z <= hi.Z+1e-9
	}
	boxMin := Vec3{X: 0, Y: 0, Z: 0}
	boxMax := Vec3{X: 3, Y: 3, Z: 3}
	seed := uint64(680100)
	for trial := 0; trial < 150; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		origin := Vec3{
			X: float64(int(seed%9) - 4),
			Y: float64(int((seed>>8)%9) - 4),
			Z: float64(int((seed>>16)%9) - 4),
		}
		seed = seed*6364136223846793005 + 1442695040888963407
		axis := int(seed % 3)
		sign := 1.0
		if seed&1 == 1 {
			sign = -1
		}
		direction := Vec3{}
		switch axis {
		case 0:
			direction.X = sign
		case 1:
			direction.Y = sign
		default:
			direction.Z = sign
		}
		hit := IntersectRayBox(origin, direction, boxMin, boxMax)
		bruteHit := false
		for t := 0; t <= 20; t++ {
			p := Vec3{
				X: origin.X + direction.X*float64(t),
				Y: origin.Y + direction.Y*float64(t),
				Z: origin.Z + direction.Z*float64(t),
			}
			if insidePoint(p, boxMin, boxMax) {
				bruteHit = true
				break
			}
		}
		if bruteHit && !hit.Hit {
			t.Fatalf("trial %d missed a sampled interior point", trial)
		}
		if !hit.Hit {
			continue
		}
		if hit.TMin > hit.TMax {
			t.Fatalf("trial %d entry %v exceeds exit %v", trial, hit.TMin, hit.TMax)
		}
		entry := hit.TMin
		if entry < 0 {
			entry = 0
		}
		p := Vec3{
			X: origin.X + direction.X*entry,
			Y: origin.Y + direction.Y*entry,
			Z: origin.Z + direction.Z*entry,
		}
		if !insidePoint(p, boxMin, boxMax) {
			t.Fatalf("trial %d entry point %+v escaped the box", trial, p)
		}
	}
}
