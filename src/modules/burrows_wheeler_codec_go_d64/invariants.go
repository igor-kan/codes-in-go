package mod_burrows_wheeler_codec_go_d64

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrBWTInvariant
	}
	return nil
}
