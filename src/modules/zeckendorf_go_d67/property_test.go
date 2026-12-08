package mod_zeckendorf_go_d67

import "testing"

func TestProp_Zeckendorf(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	for n := int64(0); n <= 400; n++ {
		form := ZeckendorfRepresent(n)
		if form.Total != n {
			t.Fatalf("n=%d total=%d", n, form.Total)
		}
		fib := FibonacciTable(n)
		var sum int64
		prev := -2
		for _, idx := range form.Indices {
			if idx < 0 || idx >= len(fib) {
				t.Fatalf("n=%d index %d", n, idx)
			}
			if idx-prev < 2 {
				t.Fatalf("n=%d consecutive indices %d %d", n, prev, idx)
			}
			prev = idx
			sum += fib[idx]
		}
		if sum != n {
			t.Fatalf("n=%d sum=%d", n, sum)
		}
	}
	seed := uint64(777001)
	for trial := 0; trial < 100; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		n := int64(seed % 1000000)
		form := ZeckendorfRepresent(n)
		if form.Total != n {
			t.Fatalf("trial %d total %d want %d", trial, form.Total, n)
		}
	}
}
