package mod_karp_min_mean_cycle_go_d63

type WeightedEdge struct {
	From   int
	To     int
	Weight float64
}

type MeanCycleResult struct {
	Mean    float64
	Found   bool
	EdgeCnt int
}

type ModuleMeta struct {
	Slug    string
	Version int
}
