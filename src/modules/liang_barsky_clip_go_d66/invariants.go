package mod_liang_barsky_clip_go_d66

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrLbInvariant
	}
	return nil
}
