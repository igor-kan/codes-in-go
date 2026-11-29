package mod_robdd_reduce_go_d62

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrRobddInvariant
	}
	return nil
}
