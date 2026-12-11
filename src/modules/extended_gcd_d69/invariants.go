package mod_extended_gcd_d69

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrBezoutInvariant
	}
	return nil
}
