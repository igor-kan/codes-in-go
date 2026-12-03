package mod_heavy_light_paths_go_d65

import "testing"

func TestUnit_HLD(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	h := BuildHLD(5, []HLEdge{{U: 0, V: 1}, {U: 1, V: 2}, {U: 2, V: 3}, {U: 3, V: 4}}, []int64{1, 2, 3, 4, 5})
    if got := h.PathSum(0, 4); got != 15 {
        t.Fatalf("path sum = %d", got)
    }
    if got := h.PathSum(2, 4); got != 12 {
        t.Fatalf("suffix path sum = %d", got)
    }
    if got := h.SubtreeSum(1); got != 14 {
        t.Fatalf("subtree sum = %d", got)
    }
    star := BuildHLD(4, []HLEdge{{U: 0, V: 1}, {U: 0, V: 2}, {U: 0, V: 3}}, []int64{1, 10, 20, 30})
    if got := star.PathSum(1, 2); got != 31 {
        t.Fatalf("star path sum = %d", got)
    }
    if got := star.SubtreeSum(0); got != 61 {
        t.Fatalf("star total = %d", got)
    }
    if star.PathSum(-1, 2) != 0 || star.SubtreeSum(9) != 0 {
        t.Fatalf("out of range queries must return zero")
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
