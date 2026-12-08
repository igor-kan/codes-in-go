package mod_reed_solomon_erasures_go_d66

import "testing"

func TestUnit_Rs(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	layout := RsLayout{N: 6, K: 4}
    message := []uint8{5, 17, 33, 200}
    code := RsEncode(layout, message)
    if len(code) != 6 {
        t.Fatalf("codeword length = %d want 6", len(code))
    }
    for i := 0; i < 4; i++ {
        if code[i] != message[i] {
            t.Fatalf("systematic prefix %d = %d want %d", i, code[i], message[i])
        }
    }
    erased := []bool{false, true, false, false, false, false}
    recovered, ok := RsDecode(layout, code, erased)
    if !ok {
        t.Fatal("decode with one erasure failed")
    }
    for i := 0; i < 6; i++ {
        if recovered[i] != code[i] {
            t.Fatalf("recovered symbol %d = %d want %d", i, recovered[i], code[i])
        }
    }
    tampered := append([]uint8(nil), code...)
    tampered[5] ^= 0x7f
    if _, ok := RsDecode(layout, tampered, erased); ok {
        t.Fatal("inconsistent survivor was not rejected")
    }
    tooMany := []bool{true, true, true, false, false, false}
    if _, ok := RsDecode(layout, code, tooMany); ok {
        t.Fatal("decode accepted fewer than k survivors")
    }
    if _, ok := RsDecode(RsLayout{N: 4, K: 5}, code, nil); ok {
        t.Fatal("invalid layout accepted")
    }
    if len(RsEncode(RsLayout{N: 0, K: 0}, message)) != 0 {
        t.Fatal("degenerate layout produced symbols")
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
