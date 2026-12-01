package mod_hunt_szymanski_lcs_go_d64

import "testing"

func TestUnit_Hunt(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	a := []int64{1, 2, 3, 2, 4, 1, 2}
    b := []int64{2, 4, 3, 1, 2, 1}
    res := LongestCommonSubsequence(a, b)
    if res.Length != 4 || len(res.Sequence) != 4 {
        t.Fatalf("classic LCS = %+v", res)
    }
    if LongestCommonSubsequence(nil, b).Length != 0 {
        t.Fatal("empty left sequence should have zero LCS")
    }
    same := LongestCommonSubsequence([]int64{5, 6, 7}, []int64{5, 6, 7})
    if same.Length != 3 || len(same.Sequence) != 3 {
        t.Fatalf("equal sequences = %+v", same)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
