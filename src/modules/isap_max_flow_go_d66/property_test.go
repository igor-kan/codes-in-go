package mod_isap_max_flow_go_d66

import "testing"

func TestProp_Isap(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	brute := func(n int, source int, sink int, edges []FlowEdge) int64 {
        best := int64(1) << 62
        for mask := 0; mask < (1 << n); mask++ {
            if mask&(1<<source) == 0 || mask&(1<<sink) != 0 {
                continue
            }
            var cut int64
            for _, e := range edges {
                if e.From < 0 || e.From >= n || e.To < 0 || e.To >= n || e.Cap <= 0 {
                    continue
                }
                if mask&(1<<e.From) != 0 && mask&(1<<e.To) == 0 {
                    cut += e.Cap
                }
            }
            if cut < best {
                best = cut
            }
        }
        return best
    }
    seed := uint64(99173)
    for trial := 0; trial < 50; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := 2 + int(seed%5)
        edges := make([]FlowEdge, 0, n*2)
        for k := 0; k < n*2; k++ {
            seed = seed*6364136223846793005 + 1442695040888963407
            from := int(seed % uint64(n))
            seed = seed*6364136223846793005 + 1442695040888963407
            to := int(seed % uint64(n))
            seed = seed*6364136223846793005 + 1442695040888963407
            cap := int64(seed % 10)
            if from != to {
                edges = append(edges, FlowEdge{From: from, To: to, Cap: cap})
            }
        }
        got := IsapMaxFlow(n, 0, n-1, edges).MaxFlow
        want := brute(n, 0, n-1, edges)
        if got != want {
            t.Fatalf("trial %d flow %d want %d", trial, got, want)
        }
    }
}
