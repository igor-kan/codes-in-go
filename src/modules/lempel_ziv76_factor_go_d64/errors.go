package mod_lempel_ziv76_factor_go_d64

import "errors"

var (
	ErrLZ76Invalid   = errors.New("lempel_ziv76_factor_go_d64: invalid argument")
	ErrLZ76Bounds    = errors.New("lempel_ziv76_factor_go_d64: index out of bounds")
	ErrLZ76Empty     = errors.New("lempel_ziv76_factor_go_d64: empty input")
	ErrLZ76Invariant = errors.New("lempel_ziv76_factor_go_d64: invariant violated")
)
