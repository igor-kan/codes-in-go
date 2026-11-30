package mod_duval_lyndon_factor_go_d63

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrDuvalInvalid
	}
	return nil
}
