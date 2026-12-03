package mod_bron_kerbosch_cliques_go_d65

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrBKCliqueInvalid
	}
	return nil
}
