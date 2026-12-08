package mod_grundy_subtraction_go_d67

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrGrundyInvariant
	}
	return nil
}
