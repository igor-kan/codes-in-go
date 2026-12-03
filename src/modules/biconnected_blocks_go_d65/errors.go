package mod_biconnected_blocks_go_d65

import "errors"

var (
	ErrBiCompInvalid   = errors.New("biconnected_blocks_go_d65: invalid argument")
	ErrBiCompBounds    = errors.New("biconnected_blocks_go_d65: index out of bounds")
	ErrBiCompEmpty     = errors.New("biconnected_blocks_go_d65: empty input")
	ErrBiCompInvariant = errors.New("biconnected_blocks_go_d65: invariant violated")
)
