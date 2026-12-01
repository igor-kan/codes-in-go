package mod_lempel_ziv76_factor_go_d64

import "testing"

func TestProp_LZ76(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	contains := func(hay, needle string) bool {
        if needle == "" {
            return true
        }
        if len(needle) > len(hay) {
            return false
        }
        for i := 0; i+len(needle) <= len(hay); i++ {
            if hay[i:i+len(needle)] == needle {
                return true
            }
        }
        return false
    }
    alphabet := []byte{'a', 'b', 'c'}
    seed := uint64(123456789)
    for trial := 0; trial < 40; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        length := int(seed % 19)
        buf := make([]byte, length)
        for k := range buf {
            seed = seed*6364136223846793005 + 1442695040888963407
            buf[k] = alphabet[int(seed>>33)%len(alphabet)]
        }
        text := string(buf)
        rep := FactorLZ76(text)
        joined := ""
        for _, f := range rep.Factors {
            if f.Start < 0 || f.End > len(text) || f.Start >= f.End {
                t.Fatalf("bad range %+v for %q", f, text)
            }
            if text[f.Start:f.End] != f.Text {
                t.Fatalf("range text mismatch %+v for %q", f, text)
            }
            joined += f.Text
        }
        if joined != text {
            t.Fatalf("concatenation %q != %q", joined, text)
        }
        ref := 0
        j := 0
        for j < len(text) {
            m := 0
            for l := 1; j+l <= len(text); l++ {
                if contains(text[:j], text[j:j+l]) {
                    m = l
                } else {
                    break
                }
            }
            if j+m >= len(text) {
                ref++
                break
            }
            j = j + m + 1
            ref++
        }
        if ref != rep.Complexity {
            t.Fatalf("trial %d complexity %d != reference %d for %q", trial, rep.Complexity, ref, text)
        }
    }
}
