package mod_isap_max_flow_go_d66

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrIsapInvariant
	}
	return nil
}
