package mod_lempel_ziv76_factor_go_d64

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrLZ76Invariant
	}
	return nil
}
