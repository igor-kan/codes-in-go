package mod_max_circular_subarray_go_d68

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrCircularSumInvalid
	}
	return nil
}
