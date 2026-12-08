package mod_stirling_bell_go_d66

import "errors"

var (
	ErrBellInvalid   = errors.New("stirling_bell_go_d66: invalid argument")
	ErrBellBounds    = errors.New("stirling_bell_go_d66: index out of bounds")
	ErrBellEmpty     = errors.New("stirling_bell_go_d66: empty input")
	ErrBellInvariant = errors.New("stirling_bell_go_d66: invariant violated")
)
