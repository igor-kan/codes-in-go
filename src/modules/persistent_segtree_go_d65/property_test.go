package mod_persistent_segtree_go_d65

import "testing"

func TestProp_PSTSeg(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	seed := uint64(13579)
    for trial := 0; trial < 30; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := 1 + int(seed%10)
        values := make([]int64, n)
        for i := range values {
            seed = seed*6364136223846793005 + 1442695040888963407
            values[i] = int64(seed % 41)
        }
        pst := NewPersistentSegTree(values)
        snapshots := [][]int64{append([]int64(nil), values...)}
        version := 0
        for step := 0; step < 8; step++ {
            seed = seed*6364136223846793005 + 1442695040888963407
            idx := int(seed % uint64(n))
            seed = seed*6364136223846793005 + 1442695040888963407
            value := int64(seed % 101)
            version = pst.Update(version, idx, value)
            if version < 0 {
                t.Fatalf("trial %d update rejected", trial)
            }
            next := append([]int64(nil), snapshots[len(snapshots)-1]...)
            next[idx] = value
            snapshots = append(snapshots, next)
        }
        if len(snapshots) != len(pst.Roots) {
            t.Fatalf("trial %d version count %d != %d", trial, len(pst.Roots), len(snapshots))
        }
        for v := range snapshots {
            seed = seed*6364136223846793005 + 1442695040888963407
            l := int(seed % uint64(n))
            seed = seed*6364136223846793005 + 1442695040888963407
            r := int(seed % uint64(n))
            if l > r {
                l, r = r, l
            }
            var want int64
            for i := l; i <= r; i++ {
                want += snapshots[v][i]
            }
            if got := pst.Query(v, l, r); got != want {
                t.Fatalf("trial %d version %d range %d-%d got %d want %d", trial, v, l, r, got, want)
            }
        }
    }
}
