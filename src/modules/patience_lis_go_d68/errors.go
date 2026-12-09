package mod_patience_lis_go_d68

import "errors"

var (
	ErrPatienceLisInvalid   = errors.New("patience_lis_go_d68: invalid argument")
	ErrPatienceLisBounds    = errors.New("patience_lis_go_d68: index out of bounds")
	ErrPatienceLisEmpty     = errors.New("patience_lis_go_d68: empty input")
	ErrPatienceLisInvariant = errors.New("patience_lis_go_d68: invariant violated")
)
