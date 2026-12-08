package mod_isap_max_flow_go_d66

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrIsapInvalid
	}
	return nil
}
