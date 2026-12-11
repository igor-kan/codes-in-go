package mod_gray_code_d69

import "testing"

func TestProp_GrayCode(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	popcount := func(x uint64) int {
        count := 0
        for x != 0 {
            count += int(x & 1)
            x >>= 1
        }
        return count
    }
    seed := uint64(690600)
    for trial := 0; trial < 200; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        value := seed ^ (seed >> 17)
        if GrayDecode(GrayEncode(value)) != value {
            t.Fatalf("trial %d round trip failed", trial)
        }
    }
    for bits := 0; bits <= 12; bits++ {
        sequence := BuildGraySequence(bits)
        if len(sequence.Codes) != 1<<bits {
            t.Fatalf("bits %d length %d", bits, len(sequence.Codes))
        }
        if sequence.Codes[0] != 0 {
            t.Fatalf("bits %d first code %d", bits, sequence.Codes[0])
        }
        seen := make(map[uint64]bool, len(sequence.Codes))
        for i, code := range sequence.Codes {
            if seen[code] {
                t.Fatalf("bits %d duplicate code %d", bits, code)
            }
            seen[code] = true
            if code >= uint64(1)<<uint(bits) {
                t.Fatalf("bits %d code %d out of range", bits, code)
            }
            if i > 0 && popcount(sequence.Codes[i-1]^code) != 1 {
                t.Fatalf("bits %d transition %d is not one bit", bits, i)
            }
        }
    }
}
