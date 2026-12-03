package mod_kcore_peeling_go_d65

type CoreDecomposer interface {
    Decompose(nodes int, edges []KCoreEdge) KCoreResult
}

type TaggedComponent interface {
	ModuleSlug() string
}
