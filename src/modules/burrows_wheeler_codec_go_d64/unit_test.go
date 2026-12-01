package mod_burrows_wheeler_codec_go_d64

import "testing"

func TestUnit_BWT(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	payload := BWTTransform([]byte("banana"))
    if payload.Primary != 3 || string(payload.Last) != "nnbaaa" {
        t.Fatalf("banana transform = %+v", payload)
    }
    restored, err := BWTInverse(payload)
    if err != nil || string(restored) != "banana" {
        t.Fatalf("banana inverse = %q err=%v", restored, err)
    }
    empty := BWTTransform(nil)
    if len(empty.Last) != 0 || empty.Primary != 0 {
        t.Fatalf("empty transform = %+v", empty)
    }
    if _, err := BWTInverse(BWTPayload{Last: []byte("abc"), Primary: 9}); err == nil {
        t.Fatal("expected primary bounds error")
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
