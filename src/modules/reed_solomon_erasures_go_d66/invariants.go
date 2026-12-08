package mod_reed_solomon_erasures_go_d66

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrRsInvariant
	}
	return nil
}
