package mod_karp_min_mean_cycle_go_d63

type MeanCycleSolver interface {
	MinMeanCycle() MeanCycleResult
}

type TaggedComponent interface {
	ModuleSlug() string
}
