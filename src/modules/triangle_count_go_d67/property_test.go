package mod_triangle_count_go_d67

import "testing"

func TestProp_Triangle(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	brute := func(n int, edges []GraphEdge) (int64, []int64) {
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
		per := make([]int64, n)
		var total int64
		for a := 0; a < n; a++ {
			for b := a + 1; b < n; b++ {
				if !adj[a][b] {
					continue
				}
				for c := b + 1; c < n; c++ {
					if adj[a][c] && adj[b][c] {
						total++
						per[a]++
						per[b]++
						per[c]++
					}
				}
			}
		}
		return total, per
	}
	seed := uint64(20251234)
	for trial := 0; trial < 80; trial++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		n := 1 + int(seed%9)
		edges := make([]GraphEdge, 0, n*3)
		edgeCount := int(seed % uint64(n*3+1))
		for k := 0; k < edgeCount; k++ {
			seed = seed*6364136223846793005 + 1442695040888963407
			u := int(seed % uint64(n))
			seed = seed*6364136223846793005 + 1442695040888963407
			v := int(seed % uint64(n))
			edges = append(edges, GraphEdge{U: u, V: v})
			if k%5 == 0 {
				edges = append(edges, GraphEdge{U: v, V: u})
			}
		}
		report := CountTriangles(n, edges)
		wantTotal, wantPer := brute(n, edges)
		if report.Total != wantTotal {
			t.Fatalf("trial %d total %d want %d", trial, report.Total, wantTotal)
		}
		var incidence int64
		for i := 0; i < n; i++ {
			if report.PerNode[i] != wantPer[i] {
				t.Fatalf("trial %d node %d incidence %d want %d", trial, i, report.PerNode[i], wantPer[i])
			}
			incidence += report.PerNode[i]
		}
		if incidence != report.Total*3 {
			t.Fatalf("trial %d incidence %d want %d", trial, incidence, report.Total*3)
		}
	}
}
