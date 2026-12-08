package mod_sutherland_hodgman_go_d67

type PolyPoint struct {
	X float64
	Y float64
}

type PolyResult struct {
	Vertices []PolyPoint
	Inside   bool
}

type ModuleMeta struct {
	Slug    string
	Version int
}
