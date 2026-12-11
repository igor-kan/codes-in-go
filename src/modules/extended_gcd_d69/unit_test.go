package mod_extended_gcd_d69

import "testing"

func TestUnit_Bezout(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	check := func(a, b int64) {
        result := ExtendedGCD(a, b)
        if result.GCD < 0 {
            t.Fatalf("negative gcd for %d,%d: %+v", a, b, result)
        }
        if a*result.X+b*result.Y != result.GCD {
            t.Fatalf("bezout identity fails for %d,%d: %+v", a, b, result)
        }
        if result.GCD != 0 && (a%result.GCD != 0 || b%result.GCD != 0) {
            t.Fatalf("divisibility fails for %d,%d: %+v", a, b, result)
        }
    }
    check(30, 18)
    check(13, 17)
    check(-4, 6)
    check(0, 5)
    check(7, 0)
    check(0, 0)
    if got := ExtendedGCD(30, 18).GCD; got != 6 {
        t.Fatalf("gcd(30,18) = %d want 6", got)
    }
    if got := ExtendedGCD(0, 0).GCD; got != 0 {
        t.Fatalf("gcd(0,0) = %d want 0", got)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
