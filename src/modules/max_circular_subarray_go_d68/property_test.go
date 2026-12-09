package mod_max_circular_subarray_go_d68

import "testing"

func TestProp_CircularSum(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	brute := func(values []int64) int64 {
		n := len(values)
		if n == 0 {
			return 0
		}
		best := values[0]
		for start := 0; start < n; start++ {
			var sum int64
			for length := 1; length <= n; length++ {
				sum += values[(start+length-1)%n]
				if sum > best {
					best = sum
				}
			}
		}
		return best
	}
	seed := uint64(680300)
	for trial := 0; trial < 160; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		n := 1 + int(seed%12)
		values := make([]int64, n)
		for i := range values {
			seed = seed*6364136223846793005 + 1442695040888963407
			values[i] = int64(seed%19) - 9
		}
		result := MaxCircularSubarray(values)
		want := brute(values)
		if result.Value != want {
			t.Fatalf("trial %d value %d want %d for %v", trial, result.Value, want, values)
		}
		var maxElement int64 = values[0]
		for _, v := range values {
			if v > maxElement {
				maxElement = v
			}
		}
		if result.Value < maxElement {
			t.Fatalf("trial %d value %d below maximum element %d", trial, result.Value, maxElement)
		}
	}
}
