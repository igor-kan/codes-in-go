package mod_triangle_count_go_d67

type TriangleCounter interface {
	CountTriangles(nodes int, edges []GraphEdge) TriangleReport
}

type TaggedComponent interface {
	ModuleSlug() string
}
