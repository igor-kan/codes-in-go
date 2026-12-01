package mod_golomb_ruler_branch_go_d64

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrGolombInvalid
	}
	return nil
}
