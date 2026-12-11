package mod_next_permutation_d69

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrNextPermInvariant
	}
	return nil
}
