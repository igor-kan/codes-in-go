package mod_zeckendorf_go_d67

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrZeckendorfInvalid
	}
	return nil
}
