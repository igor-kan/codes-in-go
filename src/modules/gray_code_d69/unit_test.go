package mod_gray_code_d69

import "testing"

func TestUnit_GrayCode(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	sequence := BuildGraySequence(3)
    want := []uint64{0, 1, 3, 2, 6, 7, 5, 4}
    if sequence.Bits != 3 || len(sequence.Codes) != 8 {
        t.Fatalf("sequence shape = %+v", sequence.Bits)
    }
    for i := range want {
        if sequence.Codes[i] != want[i] {
            t.Fatalf("code %d = %d want %d", i, sequence.Codes[i], want[i])
        }
    }
    for value := uint64(0); value < 64; value++ {
        if GrayDecode(GrayEncode(value)) != value {
            t.Fatalf("round trip failed for %d", value)
        }
    }
    if GrayEncode(0) != 0 || GrayDecode(0) != 0 {
        t.Fatal("zero must map to zero")
    }
    if GrayEncode(5) != 7 || GrayDecode(7) != 5 {
        t.Fatal("canonical five-to-seven mapping broken")
    }
    if empty := BuildGraySequence(0); len(empty.Codes) != 1 || empty.Codes[0] != 0 {
        t.Fatalf("zero-bit sequence = %+v", empty)
    }
    if bad := BuildGraySequence(-1); len(bad.Codes) != 0 {
        t.Fatalf("negative bit count accepted: %+v", bad)
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
