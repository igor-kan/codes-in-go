package mod_optimal_word_wrap_go_d66

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrWrapInvalid
	}
	return nil
}
