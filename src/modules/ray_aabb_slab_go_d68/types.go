package mod_ray_aabb_slab_go_d68

type Vec3 struct {
	X float64
	Y float64
	Z float64
}

type RayHit struct {
	Hit  bool
	TMin float64
	TMax float64
}

type ModuleMeta struct {
	Slug    string
	Version int
}
