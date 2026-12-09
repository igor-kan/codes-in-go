package mod_ray_aabb_slab_go_d68

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrRaySlabInvalid
	}
	return nil
}
