package mod_golomb_ruler_branch_go_d64

import "errors"

var (
	ErrGolombInvalid   = errors.New("golomb_ruler_branch_go_d64: invalid argument")
	ErrGolombBounds    = errors.New("golomb_ruler_branch_go_d64: index out of bounds")
	ErrGolombEmpty     = errors.New("golomb_ruler_branch_go_d64: empty input")
	ErrGolombInvariant = errors.New("golomb_ruler_branch_go_d64: invariant violated")
)
