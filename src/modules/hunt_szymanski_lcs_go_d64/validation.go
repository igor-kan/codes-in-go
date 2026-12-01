package mod_hunt_szymanski_lcs_go_d64

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrHuntInvalid
	}
	return nil
}
