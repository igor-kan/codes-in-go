package mod_patience_lis_go_d68

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrPatienceLisInvalid
	}
	return nil
}
