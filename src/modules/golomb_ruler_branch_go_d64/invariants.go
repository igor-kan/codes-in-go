package mod_golomb_ruler_branch_go_d64

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrGolombInvariant
	}
	return nil
}
