package mod_biconnected_blocks_go_d65

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrBiCompInvalid
	}
	return nil
}
