package mod_liang_barsky_clip_go_d66

import "testing"

func TestUnit_Lb(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	close := func(a, b float64) bool {
        d := a - b
        if d < 0 {
            d = -d
        }
        return d < 1e-9
    }
    interior, ok := LiangBarskyClip(0, 0, 10, 10, ClipPoint{2, 3}, ClipPoint{8, 9})
    if !ok || !close(interior.Start.X, 2) || !close(interior.Start.Y, 3) || !close(interior.End.X, 8) || !close(interior.End.Y, 9) {
        t.Fatalf("interior segment = %+v ok=%v", interior, ok)
    }
    crossing, ok := LiangBarskyClip(0, 0, 10, 10, ClipPoint{-5, 5}, ClipPoint{15, 5})
    if !ok || !close(crossing.Start.X, 0) || !close(crossing.Start.Y, 5) || !close(crossing.End.X, 10) || !close(crossing.End.Y, 5) {
        t.Fatalf("crossing segment = %+v ok=%v", crossing, ok)
    }
    diagonal, ok := LiangBarskyClip(0, 0, 10, 10, ClipPoint{-1, -1}, ClipPoint{11, 11})
    if !ok || !close(diagonal.Start.X, 0) || !close(diagonal.Start.Y, 0) || !close(diagonal.End.X, 10) || !close(diagonal.End.Y, 10) {
        t.Fatalf("diagonal segment = %+v ok=%v", diagonal, ok)
    }
    vertical, ok := LiangBarskyClip(0, 0, 10, 10, ClipPoint{5, -5}, ClipPoint{5, 15})
    if !ok || !close(vertical.Start.Y, 0) || !close(vertical.End.Y, 10) {
        t.Fatalf("vertical segment = %+v ok=%v", vertical, ok)
    }
    if _, ok := LiangBarskyClip(0, 0, 10, 10, ClipPoint{-10, -10}, ClipPoint{-5, -5}); ok {
        t.Fatal("outside segment was clipped")
    }
    if _, ok := LiangBarskyClip(0, 0, 10, 10, ClipPoint{20, 5}, ClipPoint{20, 5}); ok {
        t.Fatal("outside point was accepted")
    }
    point, ok := LiangBarskyClip(0, 0, 10, 10, ClipPoint{4, 4}, ClipPoint{4, 4})
    if !ok || !close(point.Start.X, 4) || !close(point.End.Y, 4) {
        t.Fatalf("interior point = %+v ok=%v", point, ok)
    }
    if _, ok := LiangBarskyClip(5, 0, 2, 10, ClipPoint{1, 1}, ClipPoint{3, 3}); ok {
        t.Fatal("inverted rectangle was accepted")
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
