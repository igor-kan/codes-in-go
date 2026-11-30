package mod_sliding_median_fenwick_go_d63

import "testing"

func TestUnit_SlideMed(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	got, err := SlidingWindowMedians([]int64{1, 3, -1, -3, 5, 3, 6, 7}, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{1, -1, -1, 3, 5, 6}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("median %d = %v, want %v", i, got[i], want[i])
		}
	}
	even, err := SlidingWindowMedians([]int64{1, 2, 3, 4}, 2)
	if err != nil || len(even) != 3 || even[0] != 1.5 || even[2] != 3.5 {
		t.Fatalf("even window medians = %v err=%v", even, err)
	}
	if _, err := SlidingWindowMedians([]int64{1}, 0); err == nil {
		t.Fatal("expected window width error")
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
