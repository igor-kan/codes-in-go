package mod_karp_min_mean_cycle_go_d63

import "testing"

func TestUnit_KarpMMC(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	g := NewKarpGraph(3)
	for _, e := range [][3]float64{{0, 1, 1}, {1, 2, 2}, {2, 0, 3}} {
		if err := g.AddEdge(int(e[0]), int(e[1]), e[2]); err != nil {
			t.Fatal(err)
		}
	}
	res := g.MinMeanCycle()
	if !res.Found || res.Mean != 2 {
		t.Fatalf("expected mean 2, got %+v", res)
	}
	acyclic := NewKarpGraph(3)
	_ = acyclic.AddEdge(0, 1, 5)
	_ = acyclic.AddEdge(1, 2, 7)
	if acyclic.MinMeanCycle().Found {
		t.Fatal("DAG has no cycle")
	}
	if err := g.AddEdge(0, 9, 1); err == nil {
		t.Fatal("expected bounds error")
	}
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
