package mod_cycle_sort_go_d67

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrCycleSortInvalid
	}
	return nil
}
