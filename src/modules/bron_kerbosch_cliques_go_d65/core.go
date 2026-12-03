package mod_bron_kerbosch_cliques_go_d65

import "sort"

func MaximalCliques(n int, edges []BKEdge) CliqueReport {
    if n <= 0 {
        return CliqueReport{Cliques: [][]int{}, MaxSize: 0, Count: 0}
    }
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
    out := make([][]int, 0)
    var rec func(r, p, x []int)
    rec = func(r, p, x []int) {
        if len(p) == 0 && len(x) == 0 {
            clique := append([]int(nil), r...)
            sort.Ints(clique)
            out = append(out, clique)
            return
        }
        pivot := -1
        best := -1
        candidates := make([]int, 0, len(p)+len(x))
        candidates = append(candidates, p...)
        candidates = append(candidates, x...)
        for _, u := range candidates {
            count := 0
            for _, v := range p {
                if adj[u][v] {
                    count++
                }
            }
            if count > best {
                best = count
                pivot = u
            }
        }
        pCopy := append([]int(nil), p...)
        for _, v := range pCopy {
            if pivot >= 0 && adj[pivot][v] {
                continue
            }
            nextP := make([]int, 0)
            for _, u := range p {
                if adj[v][u] {
                    nextP = append(nextP, u)
                }
            }
            nextX := make([]int, 0)
            for _, u := range x {
                if adj[v][u] {
                    nextX = append(nextX, u)
                }
            }
            nextR := append(append([]int(nil), r...), v)
            rec(nextR, nextP, nextX)
            remaining := make([]int, 0, len(p))
            for _, u := range p {
                if u != v {
                    remaining = append(remaining, u)
                }
            }
            p = remaining
            x = append(x, v)
        }
    }
    all := make([]int, n)
    for i := range all {
        all[i] = i
    }
    rec([]int{}, all, []int{})
    sort.Slice(out, func(i, j int) bool {
        a, b := out[i], out[j]
        for k := 0; k < len(a) && k < len(b); k++ {
            if a[k] != b[k] {
                return a[k] < b[k]
            }
        }
        return len(a) < len(b)
    })
    maxSize := 0
    for _, clique := range out {
        if len(clique) > maxSize {
            maxSize = len(clique)
        }
    }
    return CliqueReport{Cliques: out, MaxSize: maxSize, Count: len(out)}
}
