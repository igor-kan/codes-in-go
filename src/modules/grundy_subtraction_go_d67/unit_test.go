package mod_grundy_subtraction_go_d67

import "testing"

func TestUnit_Grundy(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	table := SubtractionGrundy(8, []int{1, 2})
	want := []int{0, 1, 2, 0, 1, 2, 0, 1, 2}
	for i := range want {
		if table.Values[i] != want[i] {
			t.Fatalf("grundy %d = %d want %d", i, table.Values[i], want[i])
		}
		if table.Wins[i] != (want[i] != 0) {
			t.Fatalf("win %d = %v", i, table.Wins[i])
		}
	}
	single := SubtractionGrundy(5, []int{1})
	for pile := 0; pile <= 5; pile++ {
		if single.Values[pile] != pile%2 {
			t.Fatalf("single-move grundy %d = %d", pile, single.Values[pile])
		}
	}
	odd := SubtractionGrundy(6, []int{1, 3})
	oddWant := []int{0, 1, 0, 1, 0, 1, 0}
	for i := range oddWant {
		if odd.Values[i] != oddWant[i] {
			t.Fatalf("odd grundy %d = %d want %d", i, odd.Values[i], oddWant[i])
		}
	}
	ignored := SubtractionGrundy(4, []int{0, -3, 2})
	if ignored.Values[1] != 0 || ignored.Values[2] != 1 {
		t.Fatalf("ignored moves table = %v", ignored.Values)
	}
	if empty := SubtractionGrundy(-1, []int{1}); len(empty.Values) != 0 || len(empty.Wins) != 0 {
		t.Fatalf("negative pile table = %+v", empty)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
