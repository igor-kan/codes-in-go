package mod_range_coder_arith_go_d62

import "errors"

var (
	ErrRangeCoderInvalid   = errors.New("range_coder_arith_go_d62: invalid argument")
	ErrRangeCoderBounds    = errors.New("range_coder_arith_go_d62: index out of bounds")
	ErrRangeCoderEmpty     = errors.New("range_coder_arith_go_d62: empty input")
	ErrRangeCoderInvariant = errors.New("range_coder_arith_go_d62: invariant violated")
)
