package mod_kcore_peeling_go_d65

import "container/heap"

type kItem struct {
    node int
    deg  int
}

type kHeap []kItem

func (h kHeap) Len() int {
    return len(h)
}

func (h kHeap) Less(i, j int) bool {
    if h[i].deg == h[j].deg {
        return h[i].node < h[j].node
    }
    return h[i].deg < h[j].deg
}

func (h kHeap) Swap(i, j int) {
    h[i], h[j] = h[j], h[i]
}

func (h *kHeap) Push(x any) {
    *h = append(*h, x.(kItem))
}

func (h *kHeap) Pop() any {
    old := *h
    n := len(old)
    item := old[n-1]
    *h = old[:n-1]
    return item
}

func KCoreDecomposition(n int, edges []KCoreEdge) KCoreResult {
    if n <= 0 {
        return KCoreResult{Cores: []int{}, MaxCore: 0, Counts: []int{}}
    }
    adj := make([][]int, n)
    deg := make([]int, n)
    for _, e := range edges {
        if e.U < 0 || e.U >= n || e.V < 0 || e.V >= n || e.U == e.V {
            continue
        }
        adj[e.U] = append(adj[e.U], e.V)
        adj[e.V] = append(adj[e.V], e.U)
        deg[e.U]++
        deg[e.V]++
    }
    pending := make(kHeap, 0, n)
    for v := 0; v < n; v++ {
        pending = append(pending, kItem{node: v, deg: deg[v]})
    }
    heap.Init(&pending)
    removed := make([]bool, n)
    cores := make([]int, n)
    maxCore := 0
    for pending.Len() > 0 {
        item := heap.Pop(&pending).(kItem)
        v := item.node
        if removed[v] || item.deg != deg[v] {
            continue
        }
        core := deg[v]
        cores[v] = core
        if core > maxCore {
            maxCore = core
        }
        removed[v] = true
        for _, u := range adj[v] {
            if removed[u] || deg[u] <= core {
                continue
            }
            deg[u]--
            heap.Push(&pending, kItem{node: u, deg: deg[u]})
        }
    }
    counts := make([]int, maxCore+1)
    for _, c := range cores {
        if c >= 0 && c < len(counts) {
            counts[c]++
        }
    }
    return KCoreResult{Cores: cores, MaxCore: maxCore, Counts: counts}
}
