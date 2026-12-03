package mod_dominator_tree_go_d65

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrDomTreeInvariant
	}
	return nil
}
