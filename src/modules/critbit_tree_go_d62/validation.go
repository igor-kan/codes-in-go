package mod_critbit_tree_go_d62

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrCritBitInvalid
	}
	return nil
}
