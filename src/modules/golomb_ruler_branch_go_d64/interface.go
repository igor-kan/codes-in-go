package mod_golomb_ruler_branch_go_d64

type GolombSolver interface {
    Solve(n int) (GolombRuler, error)
}

type TaggedComponent interface {
	ModuleSlug() string
}
