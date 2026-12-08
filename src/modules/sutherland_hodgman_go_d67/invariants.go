package mod_sutherland_hodgman_go_d67

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrSutherlandInvariant
	}
	return nil
}
