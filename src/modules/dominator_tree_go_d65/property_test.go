package mod_dominator_tree_go_d65

import "testing"

func TestProp_DomTree(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	reach := func(n int, edges []DomEdge, banned int) []bool {
        seen := make([]bool, n)
        if banned == 0 {
            return seen
        }
        adj := make([][]int, n)
        for _, e := range edges {
            if e.From < 0 || e.From >= n || e.To < 0 || e.To >= n {
                continue
            }
            adj[e.From] = append(adj[e.From], e.To)
        }
        stack := []int{0}
        seen[0] = true
        for len(stack) > 0 {
            u := stack[len(stack)-1]
            stack = stack[:len(stack)-1]
            for _, v := range adj[u] {
                if v != banned && !seen[v] {
                    seen[v] = true
                    stack = append(stack, v)
                }
            }
        }
        return seen
    }
    seed := uint64(987654321)
    for trial := 0; trial < 50; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := 2 + int(seed%6)
        edges := make([]DomEdge, 0, n*2)
        for i := 0; i < 2*n; i++ {
            seed = seed*6364136223846793005 + 1442695040888963407
            u := int(seed % uint64(n))
            seed = seed*6364136223846793005 + 1442695040888963407
            v := int(seed % uint64(n))
            if u != v {
                edges = append(edges, DomEdge{From: u, To: v})
            }
        }
        info := Dominators(n, edges)
        base := reach(n, edges, -1)
        for v := 1; v < n; v++ {
            if !base[v] {
                continue
            }
            id := info.Idoms[v]
            if id < 0 || id == v {
                t.Fatalf("trial %d node %d invalid idom %d", trial, v, id)
            }
            cut := reach(n, edges, id)
            if cut[v] {
                t.Fatalf("trial %d node %d not dominated by %d", trial, v, id)
            }
            cur := v
            steps := 0
            for cur != 0 {
                cur = info.Idoms[cur]
                steps++
                if cur < 0 || steps > n {
                    t.Fatalf("trial %d idom chain from %d broken", trial, v)
                }
            }
        }
    }
}
