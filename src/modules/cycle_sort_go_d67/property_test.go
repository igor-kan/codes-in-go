package mod_cycle_sort_go_d67

import "testing"

func TestProp_CycleSort(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	referenceSort := func(values []int64) []int64 {
		out := append([]int64(nil), values...)
		for i := 1; i < len(out); i++ {
			key := out[i]
			j := i - 1
			for j >= 0 && out[j] > key {
				out[j+1] = out[j]
				j--
			}
			out[j+1] = key
		}
		return out
	}
	seed := uint64(424242)
	for trial := 0; trial < 150; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		n := int(seed % 40)
		values := make([]int64, n)
		for i := range values {
			seed = seed*6364136223846793005 + 1442695040888963407
			values[i] = int64(seed%21) - 10
		}
		original := append([]int64(nil), values...)
		stats := CycleSort(values)
		want := referenceSort(original)
		for i := range values {
			if values[i] != want[i] {
				t.Fatalf("trial %d index %d = %d want %d", trial, i, values[i], want[i])
			}
		}
		var sum int64
		for _, v := range values {
			sum += v
		}
		var originalSum int64
		for _, v := range original {
			originalSum += v
		}
		if sum != originalSum {
			t.Fatalf("trial %d sum changed %d to %d", trial, originalSum, sum)
		}
		if stats.Writes > n*n {
			t.Fatalf("trial %d writes %d exceed bound", trial, stats.Writes)
		}
	}
}
