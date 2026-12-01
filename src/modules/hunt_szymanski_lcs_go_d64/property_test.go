package mod_hunt_szymanski_lcs_go_d64

import "testing"

func TestProp_Hunt(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	isSubsequence := func(sub, full []int64) bool {
        k := 0
        for _, v := range full {
            if k < len(sub) && sub[k] == v {
                k++
            }
        }
        return k == len(sub)
    }
    seed := uint64(424242)
    for trial := 0; trial < 40; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        na := 1 + int(seed%14)
        seed = seed*6364136223846793005 + 1442695040888963407
        nb := 1 + int(seed%14)
        a := make([]int64, na)
        b := make([]int64, nb)
        for i := range a {
            seed = seed*6364136223846793005 + 1442695040888963407
            a[i] = int64(seed % 5)
        }
        for i := range b {
            seed = seed*6364136223846793005 + 1442695040888963407
            b[i] = int64(seed % 5)
        }
        res := LongestCommonSubsequence(a, b)
        if !isSubsequence(res.Sequence, a) || !isSubsequence(res.Sequence, b) {
            t.Fatalf("trial %d sequence is not common", trial)
        }
        dp := make([][]int, na+1)
        for i := range dp {
            dp[i] = make([]int, nb+1)
        }
        for i := 1; i <= na; i++ {
            for j := 1; j <= nb; j++ {
                if a[i-1] == b[j-1] {
                    dp[i][j] = dp[i-1][j-1] + 1
                } else if dp[i-1][j] > dp[i][j-1] {
                    dp[i][j] = dp[i-1][j]
                } else {
                    dp[i][j] = dp[i][j-1]
                }
            }
        }
        if res.Length != dp[na][nb] || len(res.Sequence) != res.Length {
            t.Fatalf("trial %d length %d != dp %d", trial, res.Length, dp[na][nb])
        }
    }
}
