package mod_robdd_reduce_go_d62

import "errors"

var (
	ErrRobddInvalid   = errors.New("robdd_reduce_go_d62: invalid argument")
	ErrRobddBounds    = errors.New("robdd_reduce_go_d62: index out of bounds")
	ErrRobddEmpty     = errors.New("robdd_reduce_go_d62: empty input")
	ErrRobddInvariant = errors.New("robdd_reduce_go_d62: invariant violated")
)
