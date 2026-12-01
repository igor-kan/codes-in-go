package mod_burrows_wheeler_codec_go_d64

import "testing"

func TestProp_BWT(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	sortedBytes := func(b []byte) []byte {
        out := append([]byte(nil), b...)
        for i := 1; i < len(out); i++ {
            v := out[i]
            j := i - 1
            for j >= 0 && out[j] > v {
                out[j+1] = out[j]
                j--
            }
            out[j+1] = v
        }
        return out
    }
    seed := uint64(7777777)
    alphabet := []byte{'a', 'b', 'c', 'd'}
    for trial := 0; trial < 30; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        length := 1 + int(seed%15)
        data := make([]byte, length)
        for i := range data {
            seed = seed*6364136223846793005 + 1442695040888963407
            data[i] = alphabet[int(seed>>33)%len(alphabet)]
        }
        payload := BWTTransform(data)
        if payload.Primary < 0 || payload.Primary >= len(data) {
            t.Fatalf("trial %d bad primary %d", trial, payload.Primary)
        }
        if string(sortedBytes(payload.Last)) != string(sortedBytes(data)) {
            t.Fatalf("trial %d last column is not a permutation", trial)
        }
        restored, err := BWTInverse(payload)
        if err != nil || string(restored) != string(data) {
            t.Fatalf("trial %d roundtrip failed: %q", trial, restored)
        }
    }
}
