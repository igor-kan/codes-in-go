package mod_triangle_count_go_d67

func CountTriangles(nodes int, edges []GraphEdge) TriangleReport {
	if nodes <= 0 {
		return TriangleReport{Total: 0, PerNode: []int64{}}
	}
	degree := make([]int, nodes)
	seen := make(map[[2]int]struct{})
	for _, e := range edges {
		if e.U < 0 || e.U >= nodes || e.V < 0 || e.V >= nodes || e.U == e.V {
			continue
		}
		a := e.U
		b := e.V
		if a > b {
			a, b = b, a
		}
		key := [2]int{a, b}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		degree[a]++
		degree[b]++
	}
	forward := make([]map[int]struct{}, nodes)
	for i := range forward {
		forward[i] = make(map[int]struct{})
	}
	for key := range seen {
		a := key[0]
		b := key[1]
		if degree[a] < degree[b] || (degree[a] == degree[b] && a < b) {
			forward[a][b] = struct{}{}
		} else {
			forward[b][a] = struct{}{}
		}
	}
	per := make([]int64, nodes)
	var total int64
	for u := 0; u < nodes; u++ {
		for v := range forward[u] {
			for w := range forward[v] {
				if _, ok := forward[u][w]; ok {
					total++
					per[u]++
					per[v]++
					per[w]++
				}
			}
		}
	}
	return TriangleReport{Total: total, PerNode: per}
}
