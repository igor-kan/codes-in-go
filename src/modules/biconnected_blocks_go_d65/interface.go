package mod_biconnected_blocks_go_d65

type BlockPartitioner interface {
    Partition(nodes int, edges []BiEdge) BiReport
}

type TaggedComponent interface {
	ModuleSlug() string
}
