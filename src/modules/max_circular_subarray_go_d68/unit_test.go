package mod_max_circular_subarray_go_d68

import "testing"

func TestUnit_CircularSum(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	wrap := MaxCircularSubarray([]int64{5, -3, 5})
	if wrap.Value != 10 || !wrap.Wrapped {
		t.Fatalf("wrapped sum = %+v want 10 wrapped", wrap)
	}
	linear := MaxCircularSubarray([]int64{1, 2, 3})
	if linear.Value != 6 || linear.Wrapped {
		t.Fatalf("linear sum = %+v want 6", linear)
	}
	negative := MaxCircularSubarray([]int64{-3, -2, -3})
	if negative.Value != -2 || negative.Wrapped {
		t.Fatalf("all-negative sum = %+v want -2", negative)
	}
	single := MaxCircularSubarray([]int64{-5})
	if single.Value != -5 || single.Wrapped {
		t.Fatalf("single negative = %+v", single)
	}
	zero := MaxCircularSubarray([]int64{0})
	if zero.Value != 0 {
		t.Fatalf("single zero = %+v", zero)
	}
	bridge := MaxCircularSubarray([]int64{8, -1, 8})
	if bridge.Value != 16 || !bridge.Wrapped {
		t.Fatalf("bridge sum = %+v want 16", bridge)
	}
	if empty := MaxCircularSubarray(nil); empty.Value != 0 || empty.Wrapped {
		t.Fatalf("empty input = %+v", empty)
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
