package mod_persistent_segtree_go_d65

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrPSTSegInvariant
	}
	return nil
}
