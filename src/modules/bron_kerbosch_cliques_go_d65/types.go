package mod_bron_kerbosch_cliques_go_d65

type BKEdge struct {
    U int
    V int
}

type CliqueReport struct {
    Cliques [][]int
    MaxSize int
    Count   int
}

type ModuleMeta struct {
	Slug    string
	Version int
}
