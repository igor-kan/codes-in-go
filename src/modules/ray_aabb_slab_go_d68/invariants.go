package mod_ray_aabb_slab_go_d68

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrRaySlabInvariant
	}
	return nil
}
