package mod_max_product_subarray_d69

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrMaxProductInvariant
	}
	return nil
}
