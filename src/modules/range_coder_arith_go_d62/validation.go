package mod_range_coder_arith_go_d62

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrRangeCoderInvalid
	}
	return nil
}
