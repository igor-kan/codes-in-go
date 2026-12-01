package mod_lempel_ziv76_factor_go_d64

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrLZ76Invalid
	}
	return nil
}
