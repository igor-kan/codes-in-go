package mod_sutherland_hodgman_go_d67

import "testing"

func TestUnit_Sutherland(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	near := func(a, b float64) bool {
		d := a - b
		if d < 0 {
			d = -d
		}
		return d < 1e-9
	}
	area := func(poly []PolyPoint) float64 {
		if len(poly) < 3 {
			return 0
		}
		var s float64
		for i := range poly {
			j := (i + 1) % len(poly)
			s += poly[i].X*poly[j].Y - poly[j].X*poly[i].Y
		}
		if s < 0 {
			s = -s
		}
		return s / 2
	}
	box := []PolyPoint{{0, 0}, {10, 0}, {10, 10}, {0, 10}}
	same := ClipPolygon(box, 0, 0, 10, 10)
	if !same.Inside || len(same.Vertices) < 4 || !near(area(same.Vertices), 100) {
		t.Fatalf("identical box = %+v area %v", same, area(same.Vertices))
	}
	inner := []PolyPoint{{2, 2}, {8, 2}, {8, 8}, {2, 8}}
	kept := ClipPolygon(inner, 0, 0, 10, 10)
	if !kept.Inside || len(kept.Vertices) < 4 || !near(area(kept.Vertices), 36) {
		t.Fatalf("inner square = %+v area %v", kept, area(kept.Vertices))
	}
	crossing := []PolyPoint{{-5, -5}, {5, -5}, {5, 5}, {-5, 5}}
	trimmed := ClipPolygon(crossing, 0, 0, 10, 10)
	if !trimmed.Inside || !near(area(trimmed.Vertices), 25) {
		t.Fatalf("crossing square = %+v area %v", trimmed, area(trimmed.Vertices))
	}
	for _, p := range trimmed.Vertices {
		if p.X < -1e-9 || p.X > 10+1e-9 || p.Y < -1e-9 || p.Y > 10+1e-9 {
			t.Fatalf("clipped vertex escaped rectangle: %+v", p)
		}
	}
	outside := []PolyPoint{{20, 20}, {30, 20}, {30, 30}}
	if gone := ClipPolygon(outside, 0, 0, 10, 10); gone.Inside || len(gone.Vertices) != 0 {
		t.Fatalf("outside polygon = %+v", gone)
	}
	if inverted := ClipPolygon(box, 10, 0, 0, 10); inverted.Inside || len(inverted.Vertices) != 0 {
		t.Fatalf("inverted rectangle = %+v", inverted)
	}
	if empty := ClipPolygon(nil, 0, 0, 10, 10); empty.Inside || len(empty.Vertices) != 0 {
		t.Fatalf("empty polygon = %+v", empty)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
