package mod_stirling_bell_go_d66

import "testing"

func TestProp_Bell(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	choose := func(n, k int) int64 {
        if k < 0 || k > n {
            return 0
        }
        result := int64(1)
        for i := 1; i <= k; i++ {
            result = result * int64(n-k+i) / int64(i)
        }
        return result
    }
    pow := func(base, exponent int) int64 {
        result := int64(1)
        for e := 0; e < exponent; e++ {
            result *= int64(base)
        }
        return result
    }
    factorial := func(n int) int64 {
        result := int64(1)
        for i := 2; i <= n; i++ {
            result *= int64(i)
        }
        return result
    }
    surjections := func(n, k int) int64 {
        var total int64
        for j := 0; j <= k; j++ {
            term := choose(k, j) * pow(k-j, n)
            if j%2 == 0 {
                total += term
            } else {
                total -= term
            }
        }
        return total
    }
    for n := 0; n <= 8; n++ {
        var rowSum int64
        for k := 0; k <= n; k++ {
            if k > 0 {
                if got, want := StirlingSecondKind(n, k), surjections(n, k)/factorial(k); got != want {
                    t.Fatalf("S(%d,%d) = %d want %d", n, k, got, want)
                }
            }
            rowSum += StirlingFirstKind(n, k)
        }
        if rowSum != factorial(n) {
            t.Fatalf("first-kind row %d sums to %d want %d", n, rowSum, factorial(n))
        }
        var bellSum int64
        for k := 0; k <= n; k++ {
            bellSum += StirlingSecondKind(n, k)
        }
        if BellNumber(n) != bellSum {
            t.Fatalf("B(%d) = %d want row sum %d", n, BellNumber(n), bellSum)
        }
    }
    seed := uint64(14142135)
    for trial := 0; trial < 40; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := int(seed % 21)
        var convolution int64
        for k := 0; k <= n; k++ {
            convolution += choose(n, k) * BellNumber(k)
        }
        if convolution != BellNumber(n+1) {
            t.Fatalf("trial %d Bell convolution %d want %d", trial, convolution, BellNumber(n+1))
        }
    }
}
