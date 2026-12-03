package mod_biconnected_blocks_go_d65

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrBiCompInvariant
	}
	return nil
}
