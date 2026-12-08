package mod_cycle_sort_go_d67

type CycleSorter interface {
	Sort(values []int64) SortStats
}

type TaggedComponent interface {
	ModuleSlug() string
}
