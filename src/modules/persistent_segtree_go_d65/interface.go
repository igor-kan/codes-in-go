package mod_persistent_segtree_go_d65

type VersionedRangeSum interface {
    Update(version, index int, value int64) int
    Query(version, left, right int) int64
}

type TaggedComponent interface {
	ModuleSlug() string
}
