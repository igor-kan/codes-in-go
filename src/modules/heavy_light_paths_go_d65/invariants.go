package mod_heavy_light_paths_go_d65

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrHLDInvariant
	}
	return nil
}
