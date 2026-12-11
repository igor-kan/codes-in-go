package mod_spiral_matrix_d69

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrSpiralInvalid
	}
	return nil
}
