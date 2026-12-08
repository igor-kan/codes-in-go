package mod_stirling_bell_go_d66

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrBellInvalid
	}
	return nil
}
