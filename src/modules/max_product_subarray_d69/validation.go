package mod_max_product_subarray_d69

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrMaxProductInvalid
	}
	return nil
}
