package mod_hunt_szymanski_lcs_go_d64

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrHuntInvariant
	}
	return nil
}
