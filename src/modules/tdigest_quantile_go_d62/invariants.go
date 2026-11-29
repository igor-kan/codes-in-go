package mod_tdigest_quantile_go_d62

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrTDigestInvariant
	}
	return nil
}
