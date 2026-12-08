package mod_triangle_count_go_d67

type GraphEdge struct {
	U int
	V int
}

type TriangleReport struct {
	Total   int64
	PerNode []int64
}

type ModuleMeta struct {
	Slug    string
	Version int
}
