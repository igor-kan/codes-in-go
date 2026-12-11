package mod_ternary_search_d69

type UnimodalSearch interface {
    TernarySearchMax(values []int64) PeakResult
}

type TaggedComponent interface {
	ModuleSlug() string
}
