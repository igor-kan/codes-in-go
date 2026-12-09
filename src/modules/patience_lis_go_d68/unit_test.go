package mod_patience_lis_go_d68

import "testing"

func TestUnit_PatienceLis(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	classic := LongestIncreasingSubsequence([]int64{10, 9, 2, 5, 3, 7, 101, 18})
	if classic.Length != 4 || len(classic.Tails) != 4 {
		t.Fatalf("classic lis = %+v want 4", classic)
	}
	for i := 1; i < len(classic.Tails); i++ {
		if classic.Tails[i] <= classic.Tails[i-1] {
			t.Fatalf("tails not strictly increasing: %v", classic.Tails)
		}
	}
	if empty := LongestIncreasingSubsequence(nil); empty.Length != 0 || len(empty.Tails) != 0 {
		t.Fatalf("empty lis = %+v", empty)
	}
	if single := LongestIncreasingSubsequence([]int64{42}); single.Length != 1 {
		t.Fatalf("single lis = %+v", single)
	}
	if duplicates := LongestIncreasingSubsequence([]int64{2, 2, 2}); duplicates.Length != 1 {
		t.Fatalf("strict duplicate lis = %+v want 1", duplicates)
	}
	if sorted := LongestIncreasingSubsequence([]int64{1, 2, 3, 4}); sorted.Length != 4 {
		t.Fatalf("sorted lis = %+v want 4", sorted)
	}
	if reversed := LongestIncreasingSubsequence([]int64{4, 3, 2, 1}); reversed.Length != 1 {
		t.Fatalf("reversed lis = %+v want 1", reversed)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
