package mod_isap_max_flow_go_d66

type FlowSolver interface {
    MaxFlow(nodes int, source int, sink int, edges []FlowEdge) FlowReport
}

type TaggedComponent interface {
	ModuleSlug() string
}
