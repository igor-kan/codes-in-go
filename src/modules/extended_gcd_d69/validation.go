package mod_extended_gcd_d69

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrBezoutInvalid
	}
	return nil
}
