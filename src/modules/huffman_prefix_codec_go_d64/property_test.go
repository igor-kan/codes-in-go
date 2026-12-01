package mod_huffman_prefix_codec_go_d64

import "testing"

func TestProp_Huffman(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	kraftAndPrefix := func(codec *HuffmanCodec) (int, bool) {
        maxLen := 0
        for _, code := range codec.Codes {
            if len(code) > maxLen {
                maxLen = len(code)
            }
        }
        if maxLen == 0 {
            return 0, false
        }
        sum := 0
        for _, code := range codec.Codes {
            sum += 1 << (maxLen - len(code))
        }
        for a, ca := range codec.Codes {
            for b, cb := range codec.Codes {
                if a == b {
                    continue
                }
                if len(ca) <= len(cb) && cb[:len(ca)] == ca {
                    return sum, false
                }
            }
        }
        return sum, sum == 1<<maxLen
    }
    seed := uint64(31415926)
    alphabet := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'}
    for trial := 0; trial < 25; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        size := 2 + int(seed%7)
        freqs := make(map[byte]int64, size)
        for k := 0; k < size; k++ {
            seed = seed*6364136223846793005 + 1442695040888963407
            freqs[alphabet[k]] = int64(1 + seed%50)
        }
        codec, err := BuildHuffman(freqs)
        if err != nil {
            t.Fatalf("trial %d build: %v", trial, err)
        }
        seed = seed*6364136223846793005 + 1442695040888963407
        length := int(seed % 40)
        data := make([]byte, length)
        for i := range data {
            seed = seed*6364136223846793005 + 1442695040888963407
            data[i] = alphabet[int(seed>>33)%size]
        }
        encoded, err := codec.Encode(data)
        if err != nil {
            t.Fatalf("trial %d encode: %v", trial, err)
        }
        for i := 0; i < len(encoded); i++ {
            if encoded[i] != '0' && encoded[i] != '1' {
                t.Fatalf("trial %d encoded non-bit", trial)
            }
        }
        decoded, err := codec.Decode(encoded)
        if err != nil || string(decoded) != string(data) {
            t.Fatalf("trial %d roundtrip failed", trial)
        }
        if _, ok := kraftAndPrefix(codec); !ok {
            t.Fatalf("trial %d code is not a complete prefix code", trial)
        }
        if len(codec.Table()) != size {
            t.Fatalf("trial %d table size %d != %d", trial, len(codec.Table()), size)
        }
    }
}
