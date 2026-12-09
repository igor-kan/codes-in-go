package mod_sparse_table_min_go_d68

func verifyPostcondition(ok bool) error {
	if !ok {
		return ErrSparseMinInvariant
	}
	return nil
}
