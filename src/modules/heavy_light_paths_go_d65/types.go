package mod_heavy_light_paths_go_d65

type HLEdge struct {
    U int
    V int
}

type HLDTree struct {
    N      int
    Parent []int
    Depth  []int
    Size   []int
    Head   []int
    Pos    []int
    Base   []int64
    seg    []int64
}

type ModuleMeta struct {
	Slug    string
	Version int
}
