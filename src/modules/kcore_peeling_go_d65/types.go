package mod_kcore_peeling_go_d65

type KCoreEdge struct {
    U int
    V int
}

type KCoreResult struct {
    Cores   []int
    MaxCore int
    Counts  []int
}

type ModuleMeta struct {
	Slug    string
	Version int
}
