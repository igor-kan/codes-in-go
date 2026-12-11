package mod_next_permutation_d69

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrNextPermInvalid
	}
	return nil
}
