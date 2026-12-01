package mod_andrew_monotone_hull_go_d64

type HullBuilder interface {
    Build(points []HullPoint) []HullPoint
}

type TaggedComponent interface {
	ModuleSlug() string
}
