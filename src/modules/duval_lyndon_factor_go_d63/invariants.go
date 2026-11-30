package mod_duval_lyndon_factor_go_d63

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrDuvalInvariant
	}
	return nil
}
