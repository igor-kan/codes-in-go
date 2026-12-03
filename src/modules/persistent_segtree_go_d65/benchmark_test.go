package mod_persistent_segtree_go_d65

import "testing"

func Benchmark_PSTSeg(b *testing.B) {
	values := make([]int64, 32)
for i := range values {
    values[i] = int64(i)
}
pst := NewPersistentSegTree(values)
root := pst.Roots[0]
for i := 0; i < 32; i++ {
    root = pst.Update(root, i, int64(i*i))
}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += pst.Query(root, 0, 31)
	}
	_ = sink
}
