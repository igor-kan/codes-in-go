package mod_bron_kerbosch_cliques_go_d65

import "testing"

func TestProp_BKClique(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	contains := func(list [][]int, target []int) bool {
        for _, item := range list {
            if len(item) != len(target) {
                continue
            }
            same := true
            for i := range item {
                if item[i] != target[i] {
                    same = false
                    break
                }
            }
            if same {
                return true
            }
        }
        return false
    }
    seed := uint64(11235813)
    for trial := 0; trial < 40; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := 1 + int(seed%7)
        adj := make([][]bool, n)
        for i := range adj {
            adj[i] = make([]bool, n)
        }
        edges := make([]BKEdge, 0)
        for i := 0; i < n; i++ {
            for j := i + 1; j < n; j++ {
                seed = seed*6364136223846793005 + 1442695040888963407
                if seed%2 == 0 {
                    adj[i][j] = true
                    adj[j][i] = true
                    edges = append(edges, BKEdge{U: i, V: j})
                }
            }
        }
        report := MaximalCliques(n, edges)
        expected := make([][]int, 0)
        for mask := 1; mask < (1 << n); mask++ {
            clique := true
            for i := 0; i < n && clique; i++ {
                if mask&(1<<i) == 0 {
                    continue
                }
                for j := i + 1; j < n; j++ {
                    if mask&(1<<j) != 0 && !adj[i][j] {
                        clique = false
                        break
                    }
                }
            }
            if !clique {
                continue
            }
            maximal := true
            for v := 0; v < n; v++ {
                if mask&(1<<v) != 0 {
                    continue
                }
                adjacentAll := true
                for u := 0; u < n; u++ {
                    if mask&(1<<u) != 0 && !adj[v][u] {
                        adjacentAll = false
                        break
                    }
                }
                if adjacentAll {
                    maximal = false
                    break
                }
            }
            if !maximal {
                continue
            }
            items := make([]int, 0)
            for v := 0; v < n; v++ {
                if mask&(1<<v) != 0 {
                    items = append(items, v)
                }
            }
            expected = append(expected, items)
        }
        if len(expected) != report.Count {
            t.Fatalf("trial %d count %d want %d", trial, report.Count, len(expected))
        }
        for _, want := range expected {
            if !contains(report.Cliques, want) {
                t.Fatalf("trial %d missing clique %v", trial, want)
            }
        }
    }
}
