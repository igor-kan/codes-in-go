package mod_tdigest_quantile_go_d62

type Centroid struct {
	Mean   float64
	Weight float64
}

type DigestSummary struct {
	Count int64
	Min   float64
	Max   float64
	Bins  int
}

type ModuleMeta struct {
	Slug    string
	Version int
}
