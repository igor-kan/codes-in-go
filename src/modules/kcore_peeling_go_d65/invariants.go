package mod_kcore_peeling_go_d65

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrKCoreInvariant
	}
	return nil
}
