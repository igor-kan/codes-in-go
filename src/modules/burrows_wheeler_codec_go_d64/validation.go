package mod_burrows_wheeler_codec_go_d64

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrBWTInvalid
	}
	return nil
}
