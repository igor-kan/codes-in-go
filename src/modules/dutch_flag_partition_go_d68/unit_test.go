package mod_dutch_flag_partition_go_d68

import "testing"

func TestUnit_DutchFlag(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	values := []int64{2, 0, 2, 1, 1, 0}
	bounds := DutchPartition(values, 1)
	if bounds.Low != 2 || bounds.High != 4 {
		t.Fatalf("bounds = %+v want {2 4}", bounds)
	}
	want := []int64{0, 0, 1, 1, 2, 2}
	for i := range want {
		if values[i] != want[i] {
			t.Fatalf("index %d = %d want %d", i, values[i], want[i])
		}
	}
	below := []int64{1, 2, 3}
	if b := DutchPartition(below, 5); b.Low != 3 || b.High != 3 {
		t.Fatalf("all-below bounds = %+v", b)
	}
	above := []int64{7, 8}
	if b := DutchPartition(above, 5); b.Low != 0 || b.High != 0 {
		t.Fatalf("all-above bounds = %+v", b)
	}
	equal := []int64{4, 4, 4}
	if b := DutchPartition(equal, 4); b.Low != 0 || b.High != 3 {
		t.Fatalf("all-equal bounds = %+v", b)
	}
	if b := DutchPartition(nil, 3); b.Low != 0 || b.High != 0 {
		t.Fatalf("empty bounds = %+v", b)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
