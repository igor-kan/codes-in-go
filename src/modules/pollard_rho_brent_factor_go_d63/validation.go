package mod_pollard_rho_brent_factor_go_d63

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrPollardInvalid
	}
	return nil
}
