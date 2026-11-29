package mod_gap_buffer_text_go_d62

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrGapBufferInvalid
	}
	return nil
}
