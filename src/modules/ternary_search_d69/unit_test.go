package mod_ternary_search_d69

import "testing"

func TestUnit_Ternary(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	peak := TernarySearchMax([]int64{1, 2, 3, 2, 1})
    if peak.Index != 2 || peak.Value != 3 {
        t.Fatalf("middle peak = %+v", peak)
    }
    if got := TernarySearchMax([]int64{1, 2, 3, 4}); got.Index != 3 || got.Value != 4 {
        t.Fatalf("ascending peak = %+v", got)
    }
    if got := TernarySearchMax([]int64{9, 8, 7}); got.Index != 0 || got.Value != 9 {
        t.Fatalf("descending peak = %+v", got)
    }
    if got := TernarySearchMax([]int64{42}); got.Index != 0 || got.Value != 42 {
        t.Fatalf("single peak = %+v", got)
    }
    if empty := TernarySearchMax(nil); empty.Index != -1 || empty.Value != 0 {
        t.Fatalf("empty peak = %+v", empty)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
