package mod_karp_min_mean_cycle_go_d63

import "testing"

func TestProp_KarpMMC(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	g := NewKarpGraph(4)
	_ = g.AddEdge(0, 1, 1)
	_ = g.AddEdge(1, 0, 3)
	_ = g.AddEdge(1, 2, 0.5)
	_ = g.AddEdge(2, 1, 0.5)
	shifted := NewKarpGraph(4)
	for _, e := range []WeightedEdge{{0, 1, 1 + 4}, {1, 0, 3 + 4}, {1, 2, 0.5 + 4}, {2, 1, 0.5 + 4}} {
		_ = shifted.AddEdge(e.From, e.To, e.Weight)
	}
	a := g.MinMeanCycle()
	b := shifted.MinMeanCycle()
	if !a.Found || !b.Found {
		t.Fatal("expected cycles")
	}
	if d := b.Mean - a.Mean; d < 3.999999 || d > 4.000001 {
		t.Fatalf("affine shift broken: %v vs %v", a.Mean, b.Mean)
	}
	if a.Mean < 0 || a.Mean > 3 {
		t.Fatalf("mean %v outside edge range", a.Mean)
	}
}
