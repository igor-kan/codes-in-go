package mod_max_circular_subarray_go_d68

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrCircularSumInvariant
	}
	return nil
}
