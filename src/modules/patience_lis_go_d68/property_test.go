package mod_patience_lis_go_d68

import "testing"

func TestProp_PatienceLis(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	quadratic := func(values []int64) int {
		if len(values) == 0 {
			return 0
		}
		dp := make([]int, len(values))
		best := 0
		for i := range values {
			dp[i] = 1
			for j := 0; j < i; j++ {
				if values[j] < values[i] && dp[j]+1 > dp[i] {
					dp[i] = dp[j] + 1
				}
			}
			if dp[i] > best {
				best = dp[i]
			}
		}
		return best
	}
	seed := uint64(680400)
	for trial := 0; trial < 160; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		n := int(seed % 40)
		values := make([]int64, n)
		for i := range values {
			seed = seed*6364136223846793005 + 1442695040888963407
			values[i] = int64(seed%25) - 12
		}
		result := LongestIncreasingSubsequence(values)
		want := quadratic(values)
		if result.Length != want {
			t.Fatalf("trial %d length %d want %d", trial, result.Length, want)
		}
		for i := 1; i < len(result.Tails); i++ {
			if result.Tails[i] <= result.Tails[i-1] {
				t.Fatalf("trial %d tails not strictly increasing", trial)
			}
		}
	}
}
