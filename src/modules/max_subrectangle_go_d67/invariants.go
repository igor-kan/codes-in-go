package mod_max_subrectangle_go_d67

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrMaxSubrectInvariant
	}
	return nil
}
