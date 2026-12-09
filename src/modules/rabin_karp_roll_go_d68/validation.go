package mod_rabin_karp_roll_go_d68

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrRabinKarpInvalid
	}
	return nil
}
