package mod_zeckendorf_go_d67

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrZeckendorfInvariant
	}
	return nil
}
