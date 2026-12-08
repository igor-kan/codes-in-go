package mod_isap_max_flow_go_d66

import "testing"

func Benchmark_Isap(b *testing.B) {
	nodes := 40
    edges := make([]FlowEdge, 0, 2*(nodes-2))
    for i := 1; i < nodes-1; i++ {
        edges = append(edges, FlowEdge{From: 0, To: i, Cap: 5})
        edges = append(edges, FlowEdge{From: i, To: nodes - 1, Cap: 5})
    }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		sink += IsapMaxFlow(nodes, 0, nodes-1, edges).MaxFlow
	}
	_ = sink
}
