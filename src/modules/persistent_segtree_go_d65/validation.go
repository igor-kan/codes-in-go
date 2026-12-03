package mod_persistent_segtree_go_d65

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrPSTSegInvalid
	}
	return nil
}
