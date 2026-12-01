package mod_andrew_monotone_hull_go_d64

import "testing"

func TestProp_Hull(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	inside := func(hull []HullPoint, p HullPoint) bool {
        for i := 0; i < len(hull); i++ {
            j := (i + 1) % len(hull)
            if crossProduct(hull[i], hull[j], p) < 0 {
                return false
            }
        }
        return true
    }
    seed := uint64(987654321)
    for trial := 0; trial < 30; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        count := 3 + int(seed%14)
        pts := make([]HullPoint, count)
        for k := range pts {
            seed = seed*6364136223846793005 + 1442695040888963407
            x := int64(seed%41) - 20
            seed = seed*6364136223846793005 + 1442695040888963407
            y := int64(seed%41) - 20
            pts[k] = HullPoint{X: x, Y: y}
        }
        hull := ConvexHull(pts)
        if len(hull) > len(pts) {
            t.Fatalf("trial %d hull larger than input", trial)
        }
        if len(hull) >= 3 {
            for i := 0; i < len(hull); i++ {
                j := (i + 1) % len(hull)
                k := (i + 2) % len(hull)
                if crossProduct(hull[i], hull[j], hull[k]) <= 0 {
                    t.Fatalf("trial %d non-convex turn at %d", trial, i)
                }
            }
            for _, p := range pts {
                if !inside(hull, p) {
                    t.Fatalf("trial %d point %+v outside hull", trial, p)
                }
            }
        }
    }
}
