package mod_rabin_karp_roll_go_d68

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrRabinKarpInvariant
	}
	return nil
}
