package mod_max_product_subarray_d69

import "testing"

func TestProp_MaxProduct(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	brute := func(values []int64) int64 {
        if len(values) == 0 {
            return 0
        }
        best := values[0]
        for i := 0; i < len(values); i++ {
            var product int64 = 1
            for j := i; j < len(values); j++ {
                product *= values[j]
                if product > best {
                    best = product
                }
            }
        }
        return best
    }
    seed := uint64(690100)
    for trial := 0; trial < 200; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := int(seed % 9)
        values := make([]int64, n)
        var maxElement int64
        for i := range values {
            seed = seed*6364136223846793005 + 1442695040888963407
            values[i] = int64(seed%5) - 2
            if i == 0 || values[i] > maxElement {
                maxElement = values[i]
            }
        }
        got := MaxProductSubarray(values)
        want := brute(values)
        if got != want {
            t.Fatalf("trial %d product %d want %d for %v", trial, got, want, values)
        }
        if n > 0 && got < maxElement {
            t.Fatalf("trial %d product %d below maximum element %d", trial, got, maxElement)
        }
        reversed := make([]int64, n)
        for i := range values {
            reversed[i] = values[n-1-i]
        }
        if MaxProductSubarray(reversed) != got {
            t.Fatalf("trial %d reversal changed the answer", trial)
        }
    }
}
