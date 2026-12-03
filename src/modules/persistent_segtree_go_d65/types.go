package mod_persistent_segtree_go_d65

type PSTNode struct {
    Left  int
    Right int
    Sum   int64
}

type PersistedSegments struct {
    N     int
    Roots []int
    nodes []PSTNode
}

type ModuleMeta struct {
	Slug    string
	Version int
}
