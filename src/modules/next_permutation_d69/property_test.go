package mod_next_permutation_d69

import "testing"

func TestProp_NextPerm(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	lexLess := func(a, b []int64) bool {
        for i := 0; i < len(a) && i < len(b); i++ {
            if a[i] != b[i] {
                return a[i] < b[i]
            }
        }
        return len(a) < len(b)
    }
    bruteNext := func(input []int64) ([]int64, bool) {
        n := len(input)
        if n < 2 {
            return append([]int64(nil), input...), false
        }
        cur := append([]int64(nil), input...)
        var best []int64
        found := false
        var rec func(k int)
        rec = func(k int) {
            if k == n {
                if lexLess(input, cur) && (!found || lexLess(cur, best)) {
                    best = append([]int64(nil), cur...)
                    found = true
                }
                return
            }
            for i := k; i < n; i++ {
                cur[k], cur[i] = cur[i], cur[k]
                rec(k + 1)
                cur[k], cur[i] = cur[i], cur[k]
            }
        }
        rec(0)
        if !found {
            return append([]int64(nil), input...), false
        }
        return best, true
    }
    seed := uint64(690200)
    for trial := 0; trial < 120; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := int(seed % 7)
        values := make([]int64, n)
        for i := range values {
            seed = seed*6364136223846793005 + 1442695040888963407
            values[i] = int64(seed % 3)
        }
        original := append([]int64(nil), values...)
        step := NextPermutation(values)
        wantValues, wantChanged := bruteNext(values)
        if step.Changed != wantChanged {
            t.Fatalf("trial %d changed %v want %v", trial, step.Changed, wantChanged)
        }
        for i := range original {
            if values[i] != original[i] {
                t.Fatalf("trial %d input mutated at %d", trial, i)
            }
        }
        if !wantChanged {
            continue
        }
        if len(step.Values) != len(wantValues) {
            t.Fatalf("trial %d length mismatch", trial)
        }
        for i := range wantValues {
            if step.Values[i] != wantValues[i] {
                t.Fatalf("trial %d index %d = %d want %d", trial, i, step.Values[i], wantValues[i])
            }
        }
    }
}
