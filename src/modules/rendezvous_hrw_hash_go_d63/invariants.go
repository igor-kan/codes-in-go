package mod_rendezvous_hrw_hash_go_d63

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrRendezvousInvariant
	}
	return nil
}
