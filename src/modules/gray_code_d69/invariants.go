package mod_gray_code_d69

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrGrayCodeInvariant
	}
	return nil
}
