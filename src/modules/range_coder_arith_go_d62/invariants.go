package mod_range_coder_arith_go_d62

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrRangeCoderInvariant
	}
	return nil
}
