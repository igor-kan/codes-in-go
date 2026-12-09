package mod_patience_lis_go_d68

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrPatienceLisInvariant
	}
	return nil
}
