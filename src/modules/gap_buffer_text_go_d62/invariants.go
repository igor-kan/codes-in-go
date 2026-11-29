package mod_gap_buffer_text_go_d62

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrGapBufferInvariant
	}
	return nil
}
