package mod_karp_min_mean_cycle_go_d63

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrKarpMMCInvariant
	}
	return nil
}
