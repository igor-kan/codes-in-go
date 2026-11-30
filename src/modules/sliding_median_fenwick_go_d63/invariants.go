package mod_sliding_median_fenwick_go_d63

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrSlideMedInvariant
	}
	return nil
}
