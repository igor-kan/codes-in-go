package mod_liang_barsky_clip_go_d66

import "testing"

func TestProp_Lb(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	slab := func(xmin, ymin, xmax, ymax float64, p0, p1 ClipPoint) (float64, float64, bool) {
        dx := p1.X - p0.X
        dy := p1.Y - p0.Y
        lo := 0.0
        hi := 1.0
        if dx == 0 {
            if p0.X < xmin || p0.X > xmax {
                return 0, 0, false
            }
        } else {
            a := (xmin - p0.X) / dx
            b := (xmax - p0.X) / dx
            if a > b {
                a, b = b, a
            }
            if a > lo {
                lo = a
            }
            if b < hi {
                hi = b
            }
            if lo > hi {
                return 0, 0, false
            }
        }
        if dy == 0 {
            if p0.Y < ymin || p0.Y > ymax {
                return 0, 0, false
            }
        } else {
            a := (ymin - p0.Y) / dy
            b := (ymax - p0.Y) / dy
            if a > b {
                a, b = b, a
            }
            if a > lo {
                lo = a
            }
            if b < hi {
                hi = b
            }
            if lo > hi {
                return 0, 0, false
            }
        }
        return lo, hi, true
    }
    near := func(a, b float64) bool {
        d := a - b
        if d < 0 {
            d = -d
        }
        return d < 1e-6
    }
    seed := uint64(31415926)
    for trial := 0; trial < 200; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        xmin := float64(int(seed%10) - 5)
        seed = seed*6364136223846793005 + 1442695040888963407
        ymin := float64(int(seed%10) - 5)
        seed = seed*6364136223846793005 + 1442695040888963407
        w := float64(1 + int(seed%15))
        seed = seed*6364136223846793005 + 1442695040888963407
        h := float64(1 + int(seed%15))
        xmax := xmin + w
        ymax := ymin + h
        seed = seed*6364136223846793005 + 1442695040888963407
        x0 := float64(int(seed%40) - 20)
        seed = seed*6364136223846793005 + 1442695040888963407
        y0 := float64(int(seed%40) - 20)
        seed = seed*6364136223846793005 + 1442695040888963407
        x1 := float64(int(seed%40) - 20)
        seed = seed*6364136223846793005 + 1442695040888963407
        y1 := float64(int(seed%40) - 20)
        p0 := ClipPoint{x0, y0}
        p1 := ClipPoint{x1, y1}
        lo, hi, want := slab(xmin, ymin, xmax, ymax, p0, p1)
        got, ok := LiangBarskyClip(xmin, ymin, xmax, ymax, p0, p1)
        if ok != want {
            t.Fatalf("trial %d ok=%v want=%v", trial, ok, want)
        }
        if !ok {
            continue
        }
        dx := x1 - x0
        dy := y1 - y0
        if !near(got.Start.X, x0+lo*dx) || !near(got.Start.Y, y0+lo*dy) || !near(got.End.X, x0+hi*dx) || !near(got.End.Y, y0+hi*dy) {
            t.Fatalf("trial %d clipped %+v want t=[%v,%v]", trial, got, lo, hi)
        }
        if got.Start.X < xmin-1e-6 || got.Start.X > xmax+1e-6 || got.End.X < xmin-1e-6 || got.End.X > xmax+1e-6 {
            t.Fatalf("trial %d x out of rectangle", trial)
        }
        if got.Start.Y < ymin-1e-6 || got.Start.Y > ymax+1e-6 || got.End.Y < ymin-1e-6 || got.End.Y > ymax+1e-6 {
            t.Fatalf("trial %d y out of rectangle", trial)
        }
    }
}
