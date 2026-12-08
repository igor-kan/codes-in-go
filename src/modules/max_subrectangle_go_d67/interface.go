package mod_max_subrectangle_go_d67

type SubrectangleSolver interface {
	BestRectangle(matrix [][]int64) MatrixRect
}

type TaggedComponent interface {
	ModuleSlug() string
}
