package mod_euler_partition_go_d66

import "testing"

func TestProp_Part(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	unbounded := func(n int) int64 {
        dp := make([]int64, n+1)
        dp[0] = 1
        for part := 1; part <= n; part++ {
            for sum := part; sum <= n; sum++ {
                dp[sum] += dp[sum-part]
            }
        }
        return dp[n]
    }
    oddParts := func(n int) int64 {
        dp := make([]int64, n+1)
        dp[0] = 1
        for part := 1; part <= n; part += 2 {
            for sum := part; sum <= n; sum++ {
                dp[sum] += dp[sum-part]
            }
        }
        return dp[n]
    }
    for n := 0; n <= 45; n++ {
        if got, want := PartitionCount(n), unbounded(n); got != want {
            t.Fatalf("p(%d) = %d want %d", n, got, want)
        }
        if got, want := DistinctPartitionCount(n), oddParts(n); got != want {
            t.Fatalf("q(%d) = %d want odd-parts %d", n, got, want)
        }
    }
    seed := uint64(16180339)
    for trial := 0; trial < 30; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := int(seed % 46)
        if got, want := PartitionCount(n), unbounded(n); got != want {
            t.Fatalf("trial %d p(%d) = %d want %d", trial, n, got, want)
        }
    }
}
