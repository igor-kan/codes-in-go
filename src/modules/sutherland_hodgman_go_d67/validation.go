package mod_sutherland_hodgman_go_d67

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrSutherlandInvalid
	}
	return nil
}
