package mod_grundy_subtraction_go_d67

type ImpartialGameSolver interface {
	Solve(maxPile int, moves []int) GrundyTable
}

type TaggedComponent interface {
	ModuleSlug() string
}
