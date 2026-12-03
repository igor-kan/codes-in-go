package mod_heavy_light_paths_go_d65

func (h *HLDTree) segSize() int {
    s := 1
    for s < h.N {
        s <<= 1
    }
    return s
}

func (h *HLDTree) segBuild(idx, l, r int) {
    if l >= h.N {
        h.seg[idx] = 0
        return
    }
    if l == r {
        h.seg[idx] = h.Base[l]
        return
    }
    mid := (l + r) / 2
    h.segBuild(2*idx, l, mid)
    h.segBuild(2*idx+1, mid+1, r)
    h.seg[idx] = h.seg[2*idx] + h.seg[2*idx+1]
}

func (h *HLDTree) segQuery(idx, l, r, ql, qr int) int64 {
    if qr < l || r < ql {
        return 0
    }
    if ql <= l && r <= qr {
        return h.seg[idx]
    }
    mid := (l + r) / 2
    return h.segQuery(2*idx, l, mid, ql, qr) + h.segQuery(2*idx+1, mid+1, r, ql, qr)
}

func BuildHLD(n int, edges []HLEdge, values []int64) *HLDTree {
    h := &HLDTree{
        N:      n,
        Parent: make([]int, n),
        Depth:  make([]int, n),
        Size:   make([]int, n),
        Head:   make([]int, n),
        Pos:    make([]int, n),
        Base:   make([]int64, n),
    }
    if n <= 0 {
        return h
    }
    for i := range h.Parent {
        h.Parent[i] = -1
    }
    adj := make([][]int, n)
    for _, e := range edges {
        if e.U < 0 || e.U >= n || e.V < 0 || e.V >= n || e.U == e.V {
            continue
        }
        adj[e.U] = append(adj[e.U], e.V)
        adj[e.V] = append(adj[e.V], e.U)
    }
    order := make([]int, 0, n)
    stack := []int{0}
    h.Parent[0] = -1
    for len(stack) > 0 {
        u := stack[len(stack)-1]
        stack = stack[:len(stack)-1]
        order = append(order, u)
        for _, v := range adj[u] {
            if v == h.Parent[u] {
                continue
            }
            h.Parent[v] = u
            h.Depth[v] = h.Depth[u] + 1
            stack = append(stack, v)
        }
    }
    heavy := make([]int, n)
    for i := range heavy {
        heavy[i] = -1
    }
    for i := len(order) - 1; i >= 0; i-- {
        u := order[i]
        h.Size[u] = 1
        best := -1
        bestSize := 0
        for _, v := range adj[u] {
            if h.Parent[v] != u {
                continue
            }
            h.Size[u] += h.Size[v]
            if h.Size[v] > bestSize {
                bestSize = h.Size[v]
                best = v
            }
        }
        heavy[u] = best
    }
    type chainSeed struct {
        node int
        head int
    }
    seeds := []chainSeed{{node: 0, head: 0}}
    counter := 0
    for len(seeds) > 0 {
        seed := seeds[len(seeds)-1]
        seeds = seeds[:len(seeds)-1]
        node := seed.node
        for node != -1 {
            h.Head[node] = seed.head
            h.Pos[node] = counter
            if node < len(values) {
                h.Base[counter] = values[node]
            }
            counter++
            for _, v := range adj[node] {
                if h.Parent[v] == node && v != heavy[node] {
                    seeds = append(seeds, chainSeed{node: v, head: v})
                }
            }
            node = heavy[node]
        }
    }
    size := h.segSize()
    h.seg = make([]int64, 2*size)
    h.segBuild(1, 0, size-1)
    return h
}

func (h *HLDTree) RangeSum(l, r int) int64 {
    if h.N <= 0 || l < 0 || r >= h.N || l > r {
        return 0
    }
    return h.segQuery(1, 0, h.segSize()-1, l, r)
}

func (h *HLDTree) PathSum(u, v int) int64 {
    if h.N <= 0 || u < 0 || u >= h.N || v < 0 || v >= h.N {
        return 0
    }
    var total int64
    for h.Head[u] != h.Head[v] {
        if h.Depth[h.Head[u]] < h.Depth[h.Head[v]] {
            u, v = v, u
        }
        total += h.RangeSum(h.Pos[h.Head[u]], h.Pos[u])
        u = h.Parent[h.Head[u]]
        if u < 0 {
            break
        }
    }
    if h.Depth[u] > h.Depth[v] {
        u, v = v, u
    }
    total += h.RangeSum(h.Pos[u], h.Pos[v])
    return total
}

func (h *HLDTree) SubtreeSum(u int) int64 {
    if h.N <= 0 || u < 0 || u >= h.N {
        return 0
    }
    return h.RangeSum(h.Pos[u], h.Pos[u]+h.Size[u]-1)
}
