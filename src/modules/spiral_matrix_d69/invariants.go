package mod_spiral_matrix_d69

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrSpiralInvariant
	}
	return nil
}
