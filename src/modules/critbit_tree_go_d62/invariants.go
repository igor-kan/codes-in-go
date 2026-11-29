package mod_critbit_tree_go_d62

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrCritBitInvariant
	}
	return nil
}
