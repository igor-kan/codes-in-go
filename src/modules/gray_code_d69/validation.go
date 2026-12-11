package mod_gray_code_d69

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrGrayCodeInvalid
	}
	return nil
}
