package mod_spiral_matrix_d69

type SpiralWalker interface {
    SpiralTraverse(matrix [][]int64) SpiralOrder
}

type TaggedComponent interface {
	ModuleSlug() string
}
