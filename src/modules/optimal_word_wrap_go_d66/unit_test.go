package mod_optimal_word_wrap_go_d66

import "testing"

func TestUnit_Wrap(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	result := OptimalWordWrap([]int64{3, 2, 2, 5}, 6)
    if result.Cost != 10 {
        t.Fatalf("cost = %d want 10", result.Cost)
    }
    if len(result.Breaks) != 3 || result.Breaks[0] != 0 || result.Breaks[1] != 1 || result.Breaks[2] != 3 {
        t.Fatalf("breaks = %v want [0 1 3]", result.Breaks)
    }
    if single := OptimalWordWrap([]int64{4}, 10); single.Cost != 0 || len(single.Breaks) != 1 || single.Breaks[0] != 0 {
        t.Fatalf("single word = %+v", single)
    }
    if pair := OptimalWordWrap([]int64{2, 2}, 5); pair.Cost != 0 {
        t.Fatalf("exact fit cost = %d want 0", pair.Cost)
    }
    if four := OptimalWordWrap([]int64{1, 1, 1, 1}, 3); four.Cost != 0 {
        t.Fatalf("four words cost = %d want 0", four.Cost)
    }
    if bad := OptimalWordWrap([]int64{5, 1}, 4); bad.Cost != -1 {
        t.Fatalf("oversized word cost = %d want -1", bad.Cost)
    }
    if empty := OptimalWordWrap(nil, 5); empty.Cost != 0 || len(empty.Breaks) != 0 {
        t.Fatalf("empty input = %+v", empty)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
