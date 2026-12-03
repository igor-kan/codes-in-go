package mod_bron_kerbosch_cliques_go_d65

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrBKCliqueInvariant
	}
	return nil
}
