package mod_huffman_prefix_codec_go_d64

import "testing"

func TestUnit_Huffman(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	codec, err := BuildHuffman(map[byte]int64{'a': 5, 'b': 2, 'c': 1, 'd': 1})
    if err != nil {
        t.Fatal(err)
    }
    encoded, err := codec.Encode([]byte("abcd"))
    if err != nil {
        t.Fatal(err)
    }
    decoded, err := codec.Decode(encoded)
    if err != nil || string(decoded) != "abcd" {
        t.Fatalf("roundtrip = %q err=%v", decoded, err)
    }
    single, err := BuildHuffman(map[byte]int64{'z': 3})
    if err != nil {
        t.Fatal(err)
    }
    if single.Codes['z'] != "0" {
        t.Fatalf("single symbol code = %q", single.Codes['z'])
    }
    if _, err := BuildHuffman(map[byte]int64{}); err == nil {
        t.Fatal("expected empty frequency error")
    }
    if _, err := codec.Encode([]byte{'x'}); err == nil {
        t.Fatal("expected unknown symbol error")
    }
    if _, err := codec.Decode("2"); err == nil {
        t.Fatal("expected malformed bit error")
    }
    if _, err := codec.Decode("0"); err == nil {
        t.Fatal("expected incomplete codeword error")
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
