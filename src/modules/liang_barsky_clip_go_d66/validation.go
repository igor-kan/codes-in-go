package mod_liang_barsky_clip_go_d66

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrLbInvalid
	}
	return nil
}
