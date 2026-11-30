package mod_sliding_median_fenwick_go_d63

type MedianTracker interface {
	Medians(seq []int64, k int) ([]float64, error)
}

type TaggedComponent interface {
	ModuleSlug() string
}
