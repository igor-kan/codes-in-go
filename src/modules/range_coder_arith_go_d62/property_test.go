package mod_range_coder_arith_go_d62

import "testing"

func TestProp_RangeCoder(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	seed := uint64(0xcafebabedeadbeef)
	next := func() uint64 {
		seed = seed*6364136223846793005 + 1442695040888963407
		return seed
	}
	for trial := 0; trial < 60; trial++ {
		length := int(next() % 48)
		payload := make([]byte, length)
		for i := range payload {
			payload[i] = byte(next() % 256)
		}
		encoded := EncodeRange(payload)
		decoded := DecodeRange(encoded)
		if string(decoded) != string(payload) {
			t.Fatalf("trial %d roundtrip mismatch (len %d)", trial, length)
		}
		if len(encoded) == 0 {
			t.Fatalf("trial %d produced empty encoding", trial)
		}
	}
	skew := make([]byte, 200)
	for i := range skew {
		skew[i] = byte(i % 3)
	}
	if len(EncodeRange(skew)) >= len(skew) {
		t.Fatalf("low-entropy stream must compress")
	}
}
