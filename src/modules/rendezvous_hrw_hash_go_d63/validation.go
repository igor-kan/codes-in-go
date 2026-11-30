package mod_rendezvous_hrw_hash_go_d63

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrRendezvousInvalid
	}
	return nil
}
