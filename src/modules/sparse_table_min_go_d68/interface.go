package mod_sparse_table_min_go_d68

type RangeMinimumQuery interface {
	Min(lo int, hi int) int64
}

type TaggedComponent interface {
	ModuleSlug() string
}
