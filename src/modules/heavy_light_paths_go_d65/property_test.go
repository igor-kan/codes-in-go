package mod_heavy_light_paths_go_d65

import "testing"

func TestProp_HLD(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	brutePath := func(adj [][]int, values []int64, u, v int) int64 {
        parent := make([]int, len(adj))
        for i := range parent {
            parent[i] = -1
        }
        parent[u] = u
        queue := []int{u}
        for len(queue) > 0 {
            x := queue[0]
            queue = queue[1:]
            for _, y := range adj[x] {
                if parent[y] == -1 {
                    parent[y] = x
                    queue = append(queue, y)
                }
            }
        }
        var total int64
        for x := v; ; x = parent[x] {
            total += values[x]
            if x == u {
                break
            }
        }
        return total
    }
    seed := uint64(5551212)
    for trial := 0; trial < 50; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        n := 1 + int(seed%11)
        parent := make([]int, n)
        parent[0] = -1
        adj := make([][]int, n)
        edges := make([]HLEdge, 0, n-1)
        for v := 1; v < n; v++ {
            seed = seed*6364136223846793005 + 1442695040888963407
            p := int(seed % uint64(v))
            parent[v] = p
            adj[p] = append(adj[p], v)
            adj[v] = append(adj[v], p)
            edges = append(edges, HLEdge{U: p, V: v})
        }
        values := make([]int64, n)
        for i := range values {
            seed = seed*6364136223846793005 + 1442695040888963407
            values[i] = int64(1 + seed%20)
        }
        h := BuildHLD(n, edges, values)
        for q := 0; q < 12; q++ {
            seed = seed*6364136223846793005 + 1442695040888963407
            u := int(seed % uint64(n))
            seed = seed*6364136223846793005 + 1442695040888963407
            v := int(seed % uint64(n))
            if got, want := h.PathSum(u, v), brutePath(adj, values, u, v); got != want {
                t.Fatalf("trial %d path %d-%d got %d want %d", trial, u, v, got, want)
            }
            seed = seed*6364136223846793005 + 1442695040888963407
            root := int(seed % uint64(n))
            var want int64
            for x := 0; x < n; x++ {
                y := x
                for y != -1 {
                    if y == root {
                        want += values[x]
                        break
                    }
                    y = parent[y]
                }
            }
            if got := h.SubtreeSum(root); got != want {
                t.Fatalf("trial %d subtree %d got %d want %d", trial, root, got, want)
            }
        }
    }
}
