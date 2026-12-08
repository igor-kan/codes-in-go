package mod_sutherland_hodgman_go_d67

import "testing"

func TestProp_Sutherland(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	near := func(a, b float64) bool {
		d := a - b
		if d < 0 {
			d = -d
		}
		return d < 1e-6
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
	seed := uint64(90210)
	for trial := 0; trial < 200; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		x1 := float64(int(seed%60) - 30)
		seed = seed*6364136223846793005 + 1442695040888963407
		y1 := float64(int(seed%60) - 30)
		seed = seed*6364136223846793005 + 1442695040888963407
		x2 := x1 + float64(1+int(seed%30))
		seed = seed*6364136223846793005 + 1442695040888963407
		y2 := y1 + float64(1+int(seed%30))
		seed = seed*6364136223846793005 + 1442695040888963407
		cx1 := float64(int(seed%40) - 20)
		seed = seed*6364136223846793005 + 1442695040888963407
		cy1 := float64(int(seed%40) - 20)
		seed = seed*6364136223846793005 + 1442695040888963407
		cx2 := cx1 + float64(1+int(seed%25))
		seed = seed*6364136223846793005 + 1442695040888963407
		cy2 := cy1 + float64(1+int(seed%25))
		poly := []PolyPoint{{x1, y1}, {x2, y1}, {x2, y2}, {x1, y2}}
		result := ClipPolygon(poly, cx1, cy1, cx2, cy2)
		minF := func(a, b float64) float64 {
			if a < b {
				return a
			}
			return b
		}
		maxF := func(a, b float64) float64 {
			if a > b {
				return a
			}
			return b
		}
		overlapW := minF(x2, cx2) - maxF(x1, cx1)
		overlapH := minF(y2, cy2) - maxF(y1, cy1)
		if overlapW < 0 {
			overlapW = 0
		}
		if overlapH < 0 {
			overlapH = 0
		}
		want := overlapW * overlapH
		if !result.Inside {
			if want > 1e-9 {
				t.Fatalf("trial %d rejected positive overlap %v", trial, want)
			}
			continue
		}
		if !near(area(result.Vertices), want) {
			t.Fatalf("trial %d area %v want %v", trial, area(result.Vertices), want)
		}
		for _, p := range result.Vertices {
			if p.X < cx1-1e-6 || p.X > cx2+1e-6 || p.Y < cy1-1e-6 || p.Y > cy2+1e-6 {
				t.Fatalf("trial %d vertex outside %+v", trial, p)
			}
		}
		again := ClipPolygon(result.Vertices, cx1, cy1, cx2, cy2)
		if !near(area(again.Vertices), area(result.Vertices)) {
			t.Fatalf("trial %d clipping not idempotent", trial)
		}
	}
}
