package mod_reed_solomon_erasures_go_d66

import "testing"

func TestProp_Rs(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	seed := uint64(20241234)
    for trial := 0; trial < 40; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        k := 1 + int(seed%6)
        seed = seed*6364136223846793005 + 1442695040888963407
        n := k + int(seed%5)
        if n > 10 {
            n = 10
        }
        layout := RsLayout{N: n, K: k}
        message := make([]uint8, k)
        for i := range message {
            seed = seed*6364136223846793005 + 1442695040888963407
            message[i] = uint8(seed >> 33)
        }
        code := RsEncode(layout, message)
        if len(code) != n {
            t.Fatalf("trial %d codeword length %d want %d", trial, len(code), n)
        }
        erasable := n - k
        erased := make([]bool, n)
        count := 0
        for i := 0; i < n; i++ {
            seed = seed*6364136223846793005 + 1442695040888963407
            if count < erasable && seed%3 == 0 {
                erased[i] = true
                count++
            }
        }
        recovered, ok := RsDecode(layout, code, erased)
        if !ok {
            t.Fatalf("trial %d failed with %d erasures", trial, count)
        }
        for i := 0; i < n; i++ {
            if recovered[i] != code[i] {
                t.Fatalf("trial %d symbol %d = %d want %d", trial, i, recovered[i], code[i])
            }
        }
        if n >= 2 {
            over := make([]bool, n)
            extra := n - k + 1
            for i := 0; i < n && extra > 0; i++ {
                over[i] = true
                extra--
            }
            if _, ok := RsDecode(layout, code, over); ok {
                t.Fatalf("trial %d accepted an over-erased word", trial)
            }
        }
    }
}
