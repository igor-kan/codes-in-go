package mod_next_permutation_d69

import "testing"

func TestUnit_NextPerm(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	ascending := NextPermutation([]int64{1, 2, 3})
    if !ascending.Changed || ascending.Values[0] != 1 || ascending.Values[1] != 3 || ascending.Values[2] != 2 {
        t.Fatalf("ascending step = %+v", ascending)
    }
    descending := NextPermutation([]int64{3, 2, 1})
    if descending.Changed || descending.Values[0] != 3 || descending.Values[2] != 1 {
        t.Fatalf("descending step = %+v", descending)
    }
    duplicated := NextPermutation([]int64{1, 1, 5})
    if !duplicated.Changed || duplicated.Values[0] != 1 || duplicated.Values[1] != 5 || duplicated.Values[2] != 1 {
        t.Fatalf("duplicate step = %+v", duplicated)
    }
    pivot := NextPermutation([]int64{1, 3, 2})
    if !pivot.Changed || pivot.Values[0] != 2 || pivot.Values[1] != 1 || pivot.Values[2] != 3 {
        t.Fatalf("pivot step = %+v", pivot)
    }
    if single := NextPermutation([]int64{7}); single.Changed || len(single.Values) != 1 {
        t.Fatalf("single step = %+v", single)
    }
    if empty := NextPermutation(nil); empty.Changed || len(empty.Values) != 0 {
        t.Fatalf("empty step = %+v", empty)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
