package mod_stirling_bell_go_d66

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrBellInvariant
	}
	return nil
}
