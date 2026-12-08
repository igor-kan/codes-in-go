package mod_max_subrectangle_go_d67

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrMaxSubrectInvalid
	}
	return nil
}
