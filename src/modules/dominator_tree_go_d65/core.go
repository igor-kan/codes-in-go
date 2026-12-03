package mod_dominator_tree_go_d65

func Dominators(n int, edges []DomEdge) DomInfo {
    if n <= 0 {
        return DomInfo{Nodes: 0, Idoms: []int{}, Order: []int{}}
    }
    adj := make([][]int, n)
    radj := make([][]int, n)
    for _, e := range edges {
        if e.From < 0 || e.From >= n || e.To < 0 || e.To >= n {
            continue
        }
        adj[e.From] = append(adj[e.From], e.To)
        radj[e.To] = append(radj[e.To], e.From)
    }
    post := make([]int, 0, n)
    visited := make([]bool, n)
    type frame struct {
        node int
        next int
    }
    stack := []frame{{node: 0}}
    visited[0] = true
    for len(stack) > 0 {
        top := &stack[len(stack)-1]
        if top.next < len(adj[top.node]) {
            nxt := adj[top.node][top.next]
            top.next++
            if !visited[nxt] {
                visited[nxt] = true
                stack = append(stack, frame{node: nxt})
            }
            continue
        }
        post = append(post, top.node)
        stack = stack[:len(stack)-1]
    }
    order := make([]int, len(post))
    for i := range post {
        order[i] = post[len(post)-1-i]
    }
    rpo := make([]int, n)
    for i := range rpo {
        rpo[i] = -1
    }
    for i, v := range order {
        rpo[v] = i
    }
    idom := make([]int, n)
    for i := range idom {
        idom[i] = -1
    }
    idom[0] = 0
    intersect := func(a, b int) int {
        for a != b {
            for rpo[a] > rpo[b] {
                a = idom[a]
            }
            for rpo[b] > rpo[a] {
                b = idom[b]
            }
        }
        return a
    }
    changed := true
    for changed {
        changed = false
        for _, v := range order {
            if v == 0 {
                continue
            }
            candidate := -1
            for _, p := range radj[v] {
                if rpo[p] < 0 || idom[p] < 0 {
                    continue
                }
                if candidate < 0 {
                    candidate = p
                } else {
                    candidate = intersect(p, candidate)
                }
            }
            if candidate >= 0 && idom[v] != candidate {
                idom[v] = candidate
                changed = true
            }
        }
    }
    return DomInfo{Nodes: n, Idoms: idom, Order: order}
}
