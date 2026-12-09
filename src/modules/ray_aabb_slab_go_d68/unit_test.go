package mod_ray_aabb_slab_go_d68

import "testing"

func TestUnit_RaySlab(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	boxMin := Vec3{X: 0, Y: 0, Z: 0}
	boxMax := Vec3{X: 1, Y: 1, Z: 1}
	hit := IntersectRayBox(Vec3{X: -1, Y: 0.5, Z: 0.5}, Vec3{X: 1, Y: 0, Z: 0}, boxMin, boxMax)
	if !hit.Hit || hit.TMin != 1 || hit.TMax != 2 {
		t.Fatalf("expected slab interval 1..2, got %+v", hit)
	}
	miss := IntersectRayBox(Vec3{X: -1, Y: 2, Z: 0.5}, Vec3{X: 1, Y: 0, Z: 0}, boxMin, boxMax)
	if miss.Hit {
		t.Fatalf("ray above the box must miss, got %+v", miss)
	}
	inside := IntersectRayBox(Vec3{X: 0.5, Y: 0.5, Z: 0.5}, Vec3{X: 0, Y: 0, Z: 1}, boxMin, boxMax)
	if !inside.Hit || inside.TMax != 0.5 {
		t.Fatalf("interior origin exit parameter wrong: %+v", inside)
	}
	away := IntersectRayBox(Vec3{X: 2, Y: 0.5, Z: 0.5}, Vec3{X: 1, Y: 0, Z: 0}, boxMin, boxMax)
	if away.Hit {
		t.Fatalf("ray pointing away must miss, got %+v", away)
	}
	swapped := IntersectRayBox(Vec3{X: -1, Y: 0.5, Z: 0.5}, Vec3{X: 1, Y: 0, Z: 0}, Vec3{X: 1, Y: 1, Z: 1}, Vec3{X: 0, Y: 0, Z: 0})
	if !swapped.Hit || swapped.TMin != 1 {
		t.Fatalf("swapped box bounds not normalised: %+v", swapped)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
