package mod_ternary_search_d69

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrTernaryInvalid
	}
	return nil
}
