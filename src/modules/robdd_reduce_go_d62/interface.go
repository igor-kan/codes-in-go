package mod_robdd_reduce_go_d62

type BooleanDiagram interface {
	Variable(i int) int
	And(a, b int) int
	Or(a, b int) int
	Xor(a, b int) int
	Not(a int) int
	Evaluate(root int, assignment []bool) bool
	SatCount(root int) uint64
}

type TaggedComponent interface {
	ModuleSlug() string
}
