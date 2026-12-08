package mod_cycle_sort_go_d67

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrCycleSortInvariant
	}
	return nil
}
