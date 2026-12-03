package mod_kcore_peeling_go_d65

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrKCoreInvalid
	}
	return nil
}
