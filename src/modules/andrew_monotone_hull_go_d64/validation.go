package mod_andrew_monotone_hull_go_d64

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrHullInvalid
	}
	return nil
}
