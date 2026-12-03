package mod_dominator_tree_go_d65

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrDomTreeInvalid
	}
	return nil
}
