package mod_pollard_rho_brent_factor_go_d63

import "testing"

func TestUnit_Pollard(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	fs, err := FactorU64(360)
	if err != nil {
		t.Fatal(err)
	}
	want := []PrimeFactor{{2, 3}, {3, 2}, {5, 1}}
	if len(fs) != len(want) {
		t.Fatalf("360 factors = %v", fs)
	}
	for i := range want {
		if fs[i] != want[i] {
			t.Fatalf("360 factor %d = %v want %v", i, fs[i], want[i])
		}
	}
	big, err := FactorU64(600851475143)
	if err != nil || len(big) != 4 || big[0].Prime != 71 || big[3].Prime != 6857 {
		t.Fatalf("large factorization = %v err=%v", big, err)
	}
	if IsPrimeU64(2305843009213693951) != true || IsPrimeU64(4294967297) != false {
		t.Fatal("primality misclassified")
	}
	if _, err := FactorU64(1); err == nil {
		t.Fatal("expected invalid input error")
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
