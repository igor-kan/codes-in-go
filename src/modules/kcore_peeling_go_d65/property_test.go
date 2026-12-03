package mod_kcore_peeling_go_d65

import "testing"

func TestProp_KCore(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	brute := func(n int, edges []KCoreEdge) []int {
        adj := make([][]bool, n)
        for i := range adj {
            adj[i] = make([]bool, n)
        }
        for _, e := range edges {
            if e.U < 0 || e.U >= n || e.V < 0 || e.V >= n || e.U == e.V {
                continue
            }
            adj[e.U][e.V] = true
            adj[e.V][e.U] = true
        }
        ref := make([]int, n)
        for mask := 1; mask < (1 << n); mask++ {
            minDeg := 1 << 30
            for v := 0; v < n; v++ {
                if mask&(1<<v) == 0 {
                    continue
                }
                d := 0
                for u := 0; u < n; u++ {
                    if mask&(1<<u) != 0 && adj[v][u] {
                        d++
                    }
                }
                if d < minDeg {
                    minDeg = d
                }
            }
            if minDeg == 1<<30 {
                minDeg = 0
            }
            for v := 0; v < n; v++ {
                if mask&(1<<v) != 0 && minDeg > ref[v] {
                    ref[v] = minDeg
                }
            }
        }
        return ref
    }
    seed := uint64(424242)
    for trial := 0; trial < 60; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := 1 + int(seed%7)
        edges := make([]KCoreEdge, 0)
        for i := 0; i < n; i++ {
            for j := i + 1; j < n; j++ {
                seed = seed*6364136223846793005 + 1442695040888963407
                if seed%2 == 0 {
                    edges = append(edges, KCoreEdge{U: i, V: j})
                }
            }
        }
        got := KCoreDecomposition(n, edges)
        want := brute(n, edges)
        for v := 0; v < n; v++ {
            if got.Cores[v] != want[v] {
                t.Fatalf("trial %d vertex %d core %d want %d", trial, v, got.Cores[v], want[v])
            }
        }
        for k := 1; k <= got.MaxCore; k++ {
            for v := 0; v < n; v++ {
                if got.Cores[v] < k {
                    continue
                }
                count := 0
                for _, e := range edges {
                    other := -1
                    if e.U == v {
                        other = e.V
                    } else if e.V == v {
                        other = e.U
                    } else {
                        continue
                    }
                    if other >= 0 && got.Cores[other] >= k {
                        count++
                    }
                }
                if count < k {
                    t.Fatalf("trial %d vertex %d has %d of %d needed neighbours in %d-core", trial, v, count, k, k)
                }
            }
        }
    }
}
