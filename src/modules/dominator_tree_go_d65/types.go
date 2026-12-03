package mod_dominator_tree_go_d65

type DomEdge struct {
    From int
    To   int
}

type DomInfo struct {
    Nodes int
    Idoms []int
    Order []int
}

type ModuleMeta struct {
	Slug    string
	Version int
}
