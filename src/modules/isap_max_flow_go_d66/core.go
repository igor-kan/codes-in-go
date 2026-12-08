package mod_isap_max_flow_go_d66

type isapEdge struct {
    to  int
    rev int
    cap int64
}

func IsapMaxFlow(nodes int, source int, sink int, edges []FlowEdge) FlowReport {
    if nodes <= 0 || source < 0 || sink < 0 || source >= nodes || sink >= nodes || source == sink {
        return FlowReport{MaxFlow: 0}
    }
    adj := make([][]isapEdge, nodes)
    for _, e := range edges {
        if e.From < 0 || e.From >= nodes || e.To < 0 || e.To >= nodes || e.From == e.To || e.Cap <= 0 {
            continue
        }
        adj[e.From] = append(adj[e.From], isapEdge{to: e.To, rev: len(adj[e.To]), cap: e.Cap})
        adj[e.To] = append(adj[e.To], isapEdge{to: e.From, rev: len(adj[e.From]) - 1, cap: 0})
    }
    level := make([]int, nodes)
    for i := range level {
        level[i] = nodes
    }
    level[sink] = 0
    queue := make([]int, 0, nodes)
    queue = append(queue, sink)
    for head := 0; head < len(queue); head++ {
        v := queue[head]
        for _, e := range adj[v] {
            u := e.to
            if adj[u][e.rev].cap > 0 && level[u] == nodes {
                level[u] = level[v] + 1
                queue = append(queue, u)
            }
        }
    }
    if level[source] >= nodes {
        return FlowReport{MaxFlow: 0}
    }
    gap := make([]int, nodes+2)
    for v := 0; v < nodes; v++ {
        if level[v] < nodes {
            gap[level[v]]++
        }
    }
    cur := make([]int, nodes)
    pre := make([]int, nodes)
    preEdge := make([]int, nodes)
    for i := range pre {
        pre[i] = -1
    }
    var flow int64
    u := source
    for level[source] < nodes {
        if u == sink {
            aug := int64(1) << 62
            v := sink
            for v != source {
                p := pre[v]
                if p < 0 {
                    break
                }
                if adj[p][preEdge[v]].cap < aug {
                    aug = adj[p][preEdge[v]].cap
                }
                v = p
            }
            if aug <= 0 {
                break
            }
            v = sink
            for v != source {
                p := pre[v]
                if p < 0 {
                    break
                }
                edge := &adj[p][preEdge[v]]
                edge.cap -= aug
                reverse := edge.rev
                adj[v][reverse].cap += aug
                v = p
            }
            flow += aug
            u = source
            continue
        }
        advanced := false
        for cur[u] < len(adj[u]) {
            i := cur[u]
            e := adj[u][i]
            if e.cap > 0 && level[u] == level[e.to]+1 {
                pre[e.to] = u
                preEdge[e.to] = i
                u = e.to
                advanced = true
                break
            }
            cur[u]++
        }
        if advanced {
            continue
        }
        gap[level[u]]--
        if gap[level[u]] == 0 {
            break
        }
        minLevel := nodes
        for i := 0; i < len(adj[u]); i++ {
            e := adj[u][i]
            if e.cap > 0 && level[e.to] < minLevel {
                minLevel = level[e.to]
            }
        }
        level[u] = minLevel + 1
        gap[level[u]]++
        cur[u] = 0
        if u != source {
            u = pre[u]
            if u < 0 {
                u = source
            }
        }
    }
    return FlowReport{MaxFlow: flow}
}
