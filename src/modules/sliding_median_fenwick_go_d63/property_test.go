package mod_sliding_median_fenwick_go_d63

import "testing"

func TestProp_SlideMed(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	seq := make([]int64, 40)
	x := int64(12345)
	for i := range seq {
		x = x*6364136223846793005 + 1442695040888963407
		seq[i] = x % 200
	}
	for _, k := range []int{1, 2, 5, 8, 13} {
		got, err := SlidingWindowMedians(seq, k)
		if err != nil || len(got) != len(seq)-k+1 {
			t.Fatalf("k=%d got %d medians err=%v", k, len(got), err)
		}
		for s := 0; s+k <= len(seq); s++ {
			win := append([]int64(nil), seq[s:s+k]...)
			for a := 1; a < len(win); a++ {
				v := win[a]
				b := a - 1
				for b >= 0 && win[b] > v {
					win[b+1] = win[b]
					b--
				}
				win[b+1] = v
			}
			var want float64
			if k%2 == 1 {
				want = float64(win[k/2])
			} else {
				want = float64(win[k/2-1])/2 + float64(win[k/2])/2
			}
			diff := got[s] - want
			if diff < 0 {
				diff = -diff
			}
			if diff > 1e-9 {
				t.Fatalf("k=%d window %d median %v want %v", k, s, got[s], want)
			}
		}
	}
}
