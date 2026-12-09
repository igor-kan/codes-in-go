package mod_dutch_flag_partition_go_d68

import "testing"

func TestProp_DutchFlag(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	seed := uint64(680600)
	for trial := 0; trial < 200; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		n := int(seed % 50)
		values := make([]int64, n)
		for i := range values {
			seed = seed*6364136223846793005 + 1442695040888963407
			values[i] = int64(seed%13) - 6
		}
		seed = seed*6364136223846793005 + 1442695040888963407
		pivot := int64(seed%13) - 6
		original := append([]int64(nil), values...)
		bounds := DutchPartition(values, pivot)
		for i := 0; i < bounds.Low; i++ {
			if values[i] >= pivot {
				t.Fatalf("trial %d low region value %d not below %d", trial, values[i], pivot)
			}
		}
		for i := bounds.Low; i < bounds.High; i++ {
			if values[i] != pivot {
				t.Fatalf("trial %d equal region value %d != %d", trial, values[i], pivot)
			}
		}
		for i := bounds.High; i < n; i++ {
			if values[i] <= pivot {
				t.Fatalf("trial %d high region value %d not above %d", trial, values[i], pivot)
			}
		}
		var sumOriginal, sumResult int64
		for i := 0; i < n; i++ {
			sumOriginal += original[i]
			sumResult += values[i]
		}
		if sumOriginal != sumResult {
			t.Fatalf("trial %d multiset sum changed", trial)
		}
	}
}
