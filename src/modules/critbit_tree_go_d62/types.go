package mod_critbit_tree_go_d62

type CritBitNode struct {
	crit  int
	left  int
	right int
	key   string
	val   int64
	leaf  bool
}

type PrefixMatch struct {
	Key string
	Val int64
}

type ModuleMeta struct {
	Slug    string
	Version int
}
