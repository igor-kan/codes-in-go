package mod_max_product_subarray_d69

import "testing"

func TestUnit_MaxProduct(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	if got := MaxProductSubarray([]int64{2, 3, -2, 4}); got != 6 {
        t.Fatalf("classic product = %d want 6", got)
    }
    if got := MaxProductSubarray([]int64{-2, 0, -1}); got != 0 {
        t.Fatalf("zero barrier = %d want 0", got)
    }
    if got := MaxProductSubarray([]int64{-2, -3, -4}); got != 12 {
        t.Fatalf("double negative = %d want 12", got)
    }
    if got := MaxProductSubarray([]int64{2, -5, -2, -4, 3}); got != 24 {
        t.Fatalf("wrapped product = %d want 24", got)
    }
    if got := MaxProductSubarray([]int64{-2}); got != -2 {
        t.Fatalf("single negative = %d want -2", got)
    }
    if got := MaxProductSubarray([]int64{0, 2}); got != 2 {
        t.Fatalf("leading zero = %d want 2", got)
    }
    if got := MaxProductSubarray(nil); got != 0 {
        t.Fatalf("empty product = %d want 0", got)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
