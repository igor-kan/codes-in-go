package mod_sparse_table_min_go_d68

import "errors"

var (
	ErrSparseMinInvalid   = errors.New("sparse_table_min_go_d68: invalid argument")
	ErrSparseMinBounds    = errors.New("sparse_table_min_go_d68: index out of bounds")
	ErrSparseMinEmpty     = errors.New("sparse_table_min_go_d68: empty input")
	ErrSparseMinInvariant = errors.New("sparse_table_min_go_d68: invariant violated")
)
