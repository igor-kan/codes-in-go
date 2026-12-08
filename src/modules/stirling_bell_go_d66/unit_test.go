package mod_stirling_bell_go_d66

import "testing"

func TestUnit_Bell(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	if got := StirlingSecondKind(4, 2); got != 7 {
        t.Fatalf("S(4,2) = %d want 7", got)
    }
    if got := StirlingSecondKind(5, 3); got != 25 {
        t.Fatalf("S(5,3) = %d want 25", got)
    }
    if got := StirlingSecondKind(6, 3); got != 90 {
        t.Fatalf("S(6,3) = %d want 90", got)
    }
    if got := StirlingSecondKind(0, 0); got != 1 {
        t.Fatalf("S(0,0) = %d want 1", got)
    }
    if got := StirlingSecondKind(3, 4); got != 0 {
        t.Fatalf("S(3,4) = %d want 0", got)
    }
    if got := StirlingFirstKind(4, 2); got != 11 {
        t.Fatalf("c(4,2) = %d want 11", got)
    }
    if got := StirlingFirstKind(5, 1); got != 24 {
        t.Fatalf("c(5,1) = %d want 24", got)
    }
    if got := StirlingFirstKind(6, 3); got != 225 {
        t.Fatalf("c(6,3) = %d want 225", got)
    }
    bells := []int64{1, 1, 2, 5, 15, 52, 203}
    for n, want := range bells {
        if got := BellNumber(n); got != want {
            t.Fatalf("B(%d) = %d want %d", n, got, want)
        }
    }
    triangle := SecondKindTriangle(5)
    if len(triangle.Rows) != 6 {
        t.Fatalf("triangle rows = %d want 6", len(triangle.Rows))
    }
    if len(triangle.Rows[5]) != 6 || triangle.Rows[5][3] != 25 {
        t.Fatalf("triangle row 5 = %v", triangle.Rows[5])
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
