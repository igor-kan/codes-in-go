package mod_reed_solomon_erasures_go_d66

import "errors"

var (
	ErrRsInvalid   = errors.New("reed_solomon_erasures_go_d66: invalid argument")
	ErrRsBounds    = errors.New("reed_solomon_erasures_go_d66: index out of bounds")
	ErrRsEmpty     = errors.New("reed_solomon_erasures_go_d66: empty input")
	ErrRsInvariant = errors.New("reed_solomon_erasures_go_d66: invariant violated")
)
