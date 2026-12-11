package mod_ternary_search_d69

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrTernaryInvariant
	}
	return nil
}
