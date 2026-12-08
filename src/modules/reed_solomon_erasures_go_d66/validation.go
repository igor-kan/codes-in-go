package mod_reed_solomon_erasures_go_d66

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrRsInvalid
	}
	return nil
}
