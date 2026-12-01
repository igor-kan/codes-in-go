package mod_golomb_ruler_branch_go_d64

import "testing"

func TestUnit_Golomb(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	known := map[int]int64{1: 0, 2: 1, 3: 3, 4: 6, 5: 11}
    for order, want := range known {
        ruler, err := OptimalGolomb(order)
        if err != nil {
            t.Fatalf("order %d: %v", order, err)
        }
        if ruler.Length != want {
            t.Fatalf("order %d length %d != %d", order, ruler.Length, want)
        }
        if !VerifyGolomb(ruler) {
            t.Fatalf("order %d ruler invalid: %+v", order, ruler)
        }
    }
    if _, err := OptimalGolomb(0); err == nil {
        t.Fatal("expected invalid order error")
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
