package mod_ternary_search_d69

import "testing"

func TestProp_Ternary(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	seed := uint64(690400)
    for trial := 0; trial < 300; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := 1 + int(seed%40)
        seed = seed*6364136223846793005 + 1442695040888963407
        peak := int(seed % uint64(n))
        values := make([]int64, n)
        values[peak] = int64(n + 10)
        for i := peak - 1; i >= 0; i-- {
            values[i] = values[i+1] - 1
        }
        for i := peak + 1; i < n; i++ {
            values[i] = values[i-1] - 1
        }
        result := TernarySearchMax(values)
        if result.Index != peak {
            t.Fatalf("trial %d index %d want %d", trial, result.Index, peak)
        }
        if result.Value != values[peak] {
            t.Fatalf("trial %d value %d want %d", trial, result.Value, values[peak])
        }
        for _, v := range values {
            if result.Value < v {
                t.Fatalf("trial %d value below element %d", trial, v)
            }
        }
    }
}
