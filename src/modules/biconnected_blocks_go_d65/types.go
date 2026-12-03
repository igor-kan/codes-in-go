package mod_biconnected_blocks_go_d65

type BiEdge struct {
    U int
    V int
}

type BiBlock struct {
    Edges []BiEdge
}

type BiReport struct {
    Blocks       []BiBlock
    Articulation []int
}

type ModuleMeta struct {
	Slug    string
	Version int
}
