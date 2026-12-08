package mod_binary_gcd_go_d67

import "testing"

func TestProp_BinaryGcd(t *testing.T) {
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
	seed := uint64(314159)
	for trial := 0; trial < 200; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		a := int64(seed % 1000000)
		seed = seed*6364136223846793005 + 1442695040888963407
		b := int64(seed % 1000000)
		got := BinaryGCD(a, b)
		want := euclid(a, b)
		if got != want {
			t.Fatalf("trial %d gcd(%d,%d) = %d want %d", trial, a, b, got, want)
		}
		if got == 0 {
			if a != 0 || b != 0 {
				t.Fatalf("trial %d zero gcd for nonzero pair", trial)
			}
			continue
		}
		if a%got != 0 || b%got != 0 {
			t.Fatalf("trial %d gcd %d does not divide %d and %d", trial, got, a, b)
		}
	}
	if BinaryGCD(123456789, 987654321) != euclid(123456789, 987654321) {
		t.Fatal("large pair mismatch")
	}
}
