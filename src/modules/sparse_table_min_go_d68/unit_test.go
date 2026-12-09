package mod_sparse_table_min_go_d68

import "testing"

func TestUnit_SparseMin(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	st := BuildSparseTable([]int64{4, 2, 7, 1, 3})
	if got := st.Min(0, 4); got != 1 {
		t.Fatalf("whole range min = %d want 1", got)
	}
	if got := st.Min(0, 1); got != 2 {
		t.Fatalf("prefix min = %d want 2", got)
	}
	if got := st.Min(2, 2); got != 7 {
		t.Fatalf("single min = %d want 7", got)
	}
	if got := st.Min(1, 3); got != 1 {
		t.Fatalf("middle min = %d want 1", got)
	}
	if got := st.Min(3, 4); got != 1 {
		t.Fatalf("suffix min = %d want 1", got)
	}
	if len(st.Levels) != 3 {
		t.Fatalf("level count = %d want 3", len(st.Levels))
	}
	if empty := BuildSparseTable(nil); len(empty.Levels) != 0 {
		t.Fatalf("empty table levels = %v", empty.Levels)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
