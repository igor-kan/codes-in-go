package mod_karp_min_mean_cycle_go_d63

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrKarpMMCInvalid
	}
	return nil
}
