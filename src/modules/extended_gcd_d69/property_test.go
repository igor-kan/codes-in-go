package mod_extended_gcd_d69

import "testing"

func TestProp_Bezout(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	euclid := func(a, b int64) int64 {
        if a < 0 {
            a = -a
        }
        if b < 0 {
            b = -b
        }
        for b != 0 {
            a, b = b, a%b
        }
        return a
    }
    seed := uint64(690300)
    for trial := 0; trial < 300; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        a := int64(seed%2000001) - 1000000
        seed = seed*6364136223846793005 + 1442695040888963407
        b := int64(seed%2000001) - 1000000
        result := ExtendedGCD(a, b)
        if result.GCD != euclid(a, b) {
            t.Fatalf("trial %d gcd %d want %d", trial, result.GCD, euclid(a, b))
        }
        if a*result.X+b*result.Y != result.GCD {
            t.Fatalf("trial %d bezout identity broken", trial)
        }
    }
}
