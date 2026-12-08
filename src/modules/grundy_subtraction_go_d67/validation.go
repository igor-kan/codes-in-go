package mod_grundy_subtraction_go_d67

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrGrundyInvalid
	}
	return nil
}
