package mod_range_coder_arith_go_d62

import "testing"

func TestUnit_RangeCoder(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	cases := [][]byte{
		[]byte(""),
		[]byte("a"),
		[]byte("hello hello hello"),
		{0, 255, 1, 254, 128, 0, 7},
	}
	for _, in := range cases {
		enc := EncodeRange(in)
		if string(DecodeRange(enc)) != string(in) {
			t.Fatalf("roundtrip failed for %v", in)
		}
	}
	long := make([]byte, 0, 400)
	for i := 0; i < 400; i++ {
		long = append(long, byte((i*37+11)%256))
	}
	if string(DecodeRange(EncodeRange(long))) != string(long) {
		t.Fatal("long roundtrip failed")
	}
	repeated := make([]byte, 1000)
	for i := range repeated {
		repeated[i] = 'a'
	}
	compressed := EncodeRange(repeated)
	if len(compressed) >= len(repeated) {
		t.Fatalf("skewed stream did not compress: %d >= %d", len(compressed), len(repeated))
	}
	if string(DecodeRange(compressed)) != string(repeated) {
		t.Fatal("skewed stream roundtrip failed")
	}
	if len(EncodeRange([]byte("aaaa"))) == 0 {
		t.Fatal("encoder produced no bytes")
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
