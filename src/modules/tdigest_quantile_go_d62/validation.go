package mod_tdigest_quantile_go_d62

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrTDigestInvalid
	}
	return nil
}
