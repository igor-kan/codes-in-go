package mod_ray_aabb_slab_go_d68

import "errors"

var (
	ErrRaySlabInvalid   = errors.New("ray_aabb_slab_go_d68: invalid argument")
	ErrRaySlabBounds    = errors.New("ray_aabb_slab_go_d68: index out of bounds")
	ErrRaySlabEmpty     = errors.New("ray_aabb_slab_go_d68: empty input")
	ErrRaySlabInvariant = errors.New("ray_aabb_slab_go_d68: invariant violated")
)
