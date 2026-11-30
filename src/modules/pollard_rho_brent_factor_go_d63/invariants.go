package mod_pollard_rho_brent_factor_go_d63

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrPollardInvariant
	}
	return nil
}
