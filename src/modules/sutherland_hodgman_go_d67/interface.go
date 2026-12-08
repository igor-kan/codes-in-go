package mod_sutherland_hodgman_go_d67

type PolygonClipper interface {
	ClipPolygon(polygon []PolyPoint, xmin float64, ymin float64, xmax float64, ymax float64) PolyResult
}

type TaggedComponent interface {
	ModuleSlug() string
}
