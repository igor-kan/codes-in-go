package mod_cycle_sort_go_d67

import "testing"

func TestUnit_CycleSort(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	values := []int64{5, 3, 1, 4, 2}
	stats := CycleSort(values)
	for i := 0; i < len(values); i++ {
		if values[i] != int64(i+1) {
			t.Fatalf("sorted value %d = %d", i, values[i])
		}
	}
	if stats.Writes == 0 {
		t.Fatal("unsorted input produced zero writes")
	}
	duplicates := []int64{3, 1, 3, 2, 1}
	CycleSort(duplicates)
	want := []int64{1, 1, 2, 3, 3}
	for i := range duplicates {
		if duplicates[i] != want[i] {
			t.Fatalf("duplicate sort %d = %d want %d", i, duplicates[i], want[i])
		}
	}
	sorted := []int64{1, 2, 3, 4}
	if s := CycleSort(sorted); s.Writes != 0 {
		t.Fatalf("sorted input writes = %d want 0", s.Writes)
	}
	var empty []int64
	if s := CycleSort(empty); s.Writes != 0 || s.Cycles != 0 {
		t.Fatalf("empty stats = %+v", s)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
