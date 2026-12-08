package mod_optimal_word_wrap_go_d66

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrWrapInvariant
	}
	return nil
}
