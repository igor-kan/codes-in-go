package mod_sliding_median_fenwick_go_d63

type WindowMedian struct {
	Start  int
	Median float64
}

type MedianReport struct {
	Window int
	Points []WindowMedian
}

type ModuleMeta struct {
	Slug    string
	Version int
}
