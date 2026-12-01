package mod_andrew_monotone_hull_go_d64

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrHullInvariant
	}
	return nil
}
