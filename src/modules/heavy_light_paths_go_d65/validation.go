package mod_heavy_light_paths_go_d65

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrHLDInvalid
	}
	return nil
}
