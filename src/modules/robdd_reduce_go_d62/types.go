package mod_robdd_reduce_go_d62

type BddStats struct {
	Nodes int
	Vars  int
}

const (
	BddFalse int = 0
	BddTrue  int = 1
)

type ModuleMeta struct {
	Slug    string
	Version int
}
