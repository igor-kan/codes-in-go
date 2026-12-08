package mod_binary_gcd_go_d67

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrBinaryGcdInvalid
	}
	return nil
}
