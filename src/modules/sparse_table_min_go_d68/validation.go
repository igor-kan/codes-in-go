package mod_sparse_table_min_go_d68

func validatePositiveCap(n int) error {
	if n <= 0 {
		return ErrSparseMinInvalid
	}
	return nil
}
