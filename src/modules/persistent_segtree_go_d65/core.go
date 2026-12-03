package mod_persistent_segtree_go_d65

func NewPersistentSegTree(values []int64) *PersistedSegments {
    p := &PersistedSegments{
        N:     len(values),
        nodes: make([]PSTNode, 0, 4*len(values)+1),
    }
    p.nodes = append(p.nodes, PSTNode{Left: -1, Right: -1})
    var build func(l, r int) int
    build = func(l, r int) int {
        idx := len(p.nodes)
        p.nodes = append(p.nodes, PSTNode{Left: -1, Right: -1})
        if l == r {
            p.nodes[idx].Sum = values[l]
            return idx
        }
        mid := (l + r) / 2
        left := build(l, mid)
        right := build(mid+1, r)
        p.nodes[idx].Left = left
        p.nodes[idx].Right = right
        p.nodes[idx].Sum = p.nodes[left].Sum + p.nodes[right].Sum
        return idx
    }
    root := -1
    if len(values) > 0 {
        root = build(0, len(values)-1)
    }
    p.Roots = []int{root}
    return p
}

func (p *PersistedSegments) Update(version, index int, value int64) int {
    if version < 0 || version >= len(p.Roots) || index < 0 || index >= p.N {
        return -1
    }
    root := p.Roots[version]
    var upd func(idx, l, r int) int
    upd = func(idx, l, r int) int {
        fresh := len(p.nodes)
        p.nodes = append(p.nodes, PSTNode{Left: -1, Right: -1})
        if l == r {
            p.nodes[fresh].Sum = value
            return fresh
        }
        cur := p.nodes[idx]
        mid := (l + r) / 2
        if index <= mid {
            nextLeft := -1
            if cur.Left >= 0 {
                nextLeft = upd(cur.Left, l, mid)
            }
            p.nodes[fresh].Left = nextLeft
            p.nodes[fresh].Right = cur.Right
        } else {
            nextRight := -1
            if cur.Right >= 0 {
                nextRight = upd(cur.Right, mid+1, r)
            }
            p.nodes[fresh].Left = cur.Left
            p.nodes[fresh].Right = nextRight
        }
        var total int64
        if p.nodes[fresh].Left >= 0 {
            total += p.nodes[p.nodes[fresh].Left].Sum
        }
        if p.nodes[fresh].Right >= 0 {
            total += p.nodes[p.nodes[fresh].Right].Sum
        }
        p.nodes[fresh].Sum = total
        return fresh
    }
    nextRoot := root
    if root >= 0 {
        nextRoot = upd(root, 0, p.N-1)
    }
    p.Roots = append(p.Roots, nextRoot)
    return len(p.Roots) - 1
}

func (p *PersistedSegments) Query(version, left, right int) int64 {
    if version < 0 || version >= len(p.Roots) || left < 0 || right >= p.N || left > right {
        return 0
    }
    var query func(idx, l, r int) int64
    query = func(idx, l, r int) int64 {
        if idx < 0 || right < l || r < left {
            return 0
        }
        if left <= l && r <= right {
            return p.nodes[idx].Sum
        }
        mid := (l + r) / 2
        return query(p.nodes[idx].Left, l, mid) + query(p.nodes[idx].Right, mid+1, r)
    }
    return query(p.Roots[version], 0, p.N-1)
}
