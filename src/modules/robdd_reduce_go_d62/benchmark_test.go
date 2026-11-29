package mod_robdd_reduce_go_d62

import "testing"

func Benchmark_Robdd(b *testing.B) {
	r := NewRobdd(10)
	x := make([]int, 10)
	for i := range x {
		x[i] = r.Variable(i)
	}
	root := r.Xor(x[0], r.Or(r.And(x[1], x[2]), r.Xor(x[3], r.And(x[4], x[5]))))
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += int64(r.SatCount(root))
	}
	_ = sink
}
