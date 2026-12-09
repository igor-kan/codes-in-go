package mod_max_circular_subarray_go_d68

type CircularSumSolver interface {
	MaxCircularSubarray(values []int64) CircularSum
}

type TaggedComponent interface {
	ModuleSlug() string
}
