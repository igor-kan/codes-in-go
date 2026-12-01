package mod_andrew_monotone_hull_go_d64

import "testing"

func TestUnit_Hull(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	square := ConvexHull([]HullPoint{{0, 0}, {2, 0}, {2, 2}, {0, 2}, {1, 1}})
    if len(square) != 4 || HullDoubleArea(square) != 8 {
        t.Fatalf("square hull = %+v area2=%d", square, HullDoubleArea(square))
    }
    collinear := ConvexHull([]HullPoint{{0, 0}, {1, 0}, {2, 0}, {1, 1}})
    if len(collinear) != 3 {
        t.Fatalf("collinear hull = %+v", collinear)
    }
    if got := ConvexHull([]HullPoint{{5, 5}, {5, 5}, {5, 5}}); len(got) != 1 {
        t.Fatalf("duplicate hull = %+v", got)
    }
    if got := ConvexHull(nil); len(got) != 0 {
        t.Fatalf("empty hull = %+v", got)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
