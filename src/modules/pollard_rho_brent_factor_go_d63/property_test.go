package mod_pollard_rho_brent_factor_go_d63

import "testing"

func TestProp_Pollard(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	for n := uint64(2); n <= 160; n++ {
		fs, err := FactorU64(n)
		if err != nil {
			t.Fatalf("factor %d: %v", n, err)
		}
		var product uint64 = 1
		last := uint64(0)
		for _, f := range fs {
			if f.Prime <= last || !IsPrimeU64(f.Prime) {
				t.Fatalf("invalid prime ordering at %d: %v", n, fs)
			}
			last = f.Prime
			for i := 0; i < f.Multiplicity; i++ {
				product *= f.Prime
			}
		}
		if product != n {
			t.Fatalf("product for %d = %d", n, product)
		}
	}
	semi, err := FactorU64(1000000016000000063)
	if err != nil || len(semi) != 2 || semi[0].Prime != 1000000007 || semi[1].Prime != 1000000009 {
		t.Fatalf("semiprime = %v err=%v", semi, err)
	}
}
