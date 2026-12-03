package mod_biconnected_blocks_go_d65

type biAdj struct {
    to int
    id int
}

func BiconnectedComponents(n int, edges []BiEdge) BiReport {
    if n <= 0 {
        return BiReport{Blocks: []BiBlock{}, Articulation: []int{}}
    }
    adj := make([][]biAdj, n)
    norm := make([]BiEdge, 0, len(edges))
    for _, e := range edges {
        if e.U < 0 || e.U >= n || e.V < 0 || e.V >= n || e.U == e.V {
            continue
        }
        id := len(norm)
        norm = append(norm, e)
        adj[e.U] = append(adj[e.U], biAdj{to: e.V, id: id})
        adj[e.V] = append(adj[e.V], biAdj{to: e.U, id: id})
    }
    disc := make([]int, n)
    low := make([]int, n)
    for i := range disc {
        disc[i] = -1
    }
    art := make([]bool, n)
    stack := make([]int, 0, len(norm))
    blocks := make([]BiBlock, 0)
    timer := 0
    var dfs func(u, parentEdge int)
    dfs = func(u, parentEdge int) {
        disc[u] = timer
        low[u] = timer
        timer++
        children := 0
        for _, a := range adj[u] {
            if a.id == parentEdge {
                continue
            }
            if disc[a.to] == -1 {
                stack = append(stack, a.id)
                children++
                dfs(a.to, a.id)
                if low[a.to] < low[u] {
                    low[u] = low[a.to]
                }
                if low[a.to] >= disc[u] {
                    comp := make([]BiEdge, 0)
                    for {
                        top := stack[len(stack)-1]
                        stack = stack[:len(stack)-1]
                        comp = append(comp, norm[top])
                        if top == a.id {
                            break
                        }
                    }
                    blocks = append(blocks, BiBlock{Edges: comp})
                    if parentEdge != -1 {
                        art[u] = true
                    }
                }
            } else if disc[a.to] < disc[u] {
                stack = append(stack, a.id)
                if disc[a.to] < low[u] {
                    low[u] = disc[a.to]
                }
            }
        }
        if parentEdge == -1 && children > 1 {
            art[u] = true
        }
    }
    for v := 0; v < n; v++ {
        if disc[v] == -1 {
            dfs(v, -1)
        }
    }
    articulation := make([]int, 0)
    for v := 0; v < n; v++ {
        if art[v] {
            articulation = append(articulation, v)
        }
    }
    return BiReport{Blocks: blocks, Articulation: articulation}
}
