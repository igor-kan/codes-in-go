package mod_binary_gcd_go_d67

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrBinaryGcdInvariant
	}
	return nil
}
