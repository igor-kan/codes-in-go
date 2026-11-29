package mod_robdd_reduce_go_d62

import "testing"

func TestProp_Robdd(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	n := 5
	r := NewRobdd(n)
	seed := uint64(0x243f6a8885a308d3)
	next := func() uint64 {
		seed = seed*6364136223846793005 + 1442695040888963407
		return seed
	}
	pool := make([]int, n)
	for i := 0; i < n; i++ {
		pool[i] = r.Variable(i)
	}
	for round := 0; round < 8; round++ {
		a := pool[int(next()%uint64(len(pool)))]
		b := pool[int(next()%uint64(len(pool)))]
		var combined int
		switch int(next() % 3) {
		case 0:
			combined = r.And(a, b)
		case 1:
			combined = r.Or(a, b)
		default:
			combined = r.Xor(a, b)
		}
		pool = append(pool, combined)
	}
	root := pool[len(pool)-1]
	var want uint64
	assign := make([]bool, n)
	for mask := 0; mask < 1<<n; mask++ {
		for i := 0; i < n; i++ {
			assign[i] = mask&(1<<i) != 0
		}
		if r.Evaluate(root, assign) {
			want++
		}
	}
	if got := r.SatCount(root); got != want {
		t.Fatalf("sat count %d want %d", got, want)
	}
	if r.SatCount(root) > uint64(1)<<uint(n) {
		t.Fatal("sat count exceeds assignment space")
	}
}
