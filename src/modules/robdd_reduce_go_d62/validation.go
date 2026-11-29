package mod_robdd_reduce_go_d62

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrRobddInvalid
	}
	return nil
}
