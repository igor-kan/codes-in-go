package mod_sliding_median_fenwick_go_d63

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrSlideMedInvalid
	}
	return nil
}
