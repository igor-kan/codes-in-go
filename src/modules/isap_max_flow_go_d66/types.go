package mod_isap_max_flow_go_d66

type FlowEdge struct {
    From int
    To   int
    Cap  int64
}

type FlowReport struct {
    MaxFlow int64
}

type ModuleMeta struct {
	Slug    string
	Version int
}
