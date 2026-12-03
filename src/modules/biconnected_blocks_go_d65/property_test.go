package mod_biconnected_blocks_go_d65

import "testing"

func TestProp_BiComp(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	comps := func(n int, edges []BiEdge, banned int) int {
        adj := make([][]int, n)
        for _, e := range edges {
            if e.U == banned || e.V == banned {
                continue
            }
            if e.U < 0 || e.U >= n || e.V < 0 || e.V >= n {
                continue
            }
            adj[e.U] = append(adj[e.U], e.V)
            adj[e.V] = append(adj[e.V], e.U)
        }
        seen := make([]bool, n)
        count := 0
        for s := 0; s < n; s++ {
            if s == banned || seen[s] {
                continue
            }
            count++
            stack := []int{s}
            seen[s] = true
            for len(stack) > 0 {
                u := stack[len(stack)-1]
                stack = stack[:len(stack)-1]
                for _, v := range adj[u] {
                    if !seen[v] {
                        seen[v] = true
                        stack = append(stack, v)
                    }
                }
            }
        }
        return count
    }
    seed := uint64(246813579)
    for trial := 0; trial < 40; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := 2 + int(seed%6)
        edges := make([]BiEdge, 0)
        for i := 0; i < n; i++ {
            for j := i + 1; j < n; j++ {
                seed = seed*6364136223846793005 + 1442695040888963407
                if seed%3 == 0 {
                    edges = append(edges, BiEdge{U: i, V: j})
                }
            }
        }
        report := BiconnectedComponents(n, edges)
        total := 0
        for _, block := range report.Blocks {
            total += len(block.Edges)
        }
        if total != len(edges) {
            t.Fatalf("trial %d blocks cover %d of %d edges", trial, total, len(edges))
        }
        before := comps(n, edges, -1)
        for v := 0; v < n; v++ {
            after := comps(n, edges, v)
            want := after > before
            found := false
            for _, a := range report.Articulation {
                if a == v {
                    found = true
                }
            }
            if found != want {
                t.Fatalf("trial %d vertex %d articulation %v want %v", trial, v, found, want)
            }
        }
        for i := 0; i < len(report.Blocks); i++ {
            for j := i + 1; j < len(report.Blocks); j++ {
                shared := make(map[int]bool)
                for _, e := range report.Blocks[i].Edges {
                    shared[e.U] = true
                    shared[e.V] = true
                }
                common := 0
                seen := make(map[int]bool)
                for _, e := range report.Blocks[j].Edges {
                    if shared[e.U] && !seen[e.U] {
                        seen[e.U] = true
                        common++
                    }
                    if shared[e.V] && !seen[e.V] {
                        seen[e.V] = true
                        common++
                    }
                }
                if common > 1 {
                    t.Fatalf("trial %d blocks %d and %d share %d vertices", trial, i, j, common)
                }
            }
        }
    }
}
