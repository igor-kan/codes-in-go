package mod_sparse_table_min_go_d68

import "testing"

func TestProp_SparseMin(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	seed := uint64(680500)
	for trial := 0; trial < 200; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		n := 1 + int(seed%24)
		values := make([]int64, n)
		for i := range values {
			seed = seed*6364136223846793005 + 1442695040888963407
			values[i] = int64(seed%2001) - 1000
		}
		st := BuildSparseTable(values)
		seed = seed*6364136223846793005 + 1442695040888963407
		lo := int(seed % uint64(n))
		seed = seed*6364136223846793005 + 1442695040888963407
		hi := lo + int(seed%uint64(n-lo))
		want := values[lo]
		for k := lo + 1; k <= hi; k++ {
			if values[k] < want {
				want = values[k]
			}
		}
		if got := st.Min(lo, hi); got != want {
			t.Fatalf("trial %d min(%d,%d) = %d want %d", trial, lo, hi, got, want)
		}
		if lo == hi && st.Min(lo, hi) != values[lo] {
			t.Fatalf("trial %d single-element query mismatch", trial)
		}
	}
}
