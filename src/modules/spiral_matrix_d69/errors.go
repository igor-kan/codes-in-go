package mod_spiral_matrix_d69

import "errors"

var (
	ErrSpiralInvalid   = errors.New("spiral_matrix_d69: invalid argument")
	ErrSpiralBounds    = errors.New("spiral_matrix_d69: index out of bounds")
	ErrSpiralEmpty     = errors.New("spiral_matrix_d69: empty input")
	ErrSpiralInvariant = errors.New("spiral_matrix_d69: invariant violated")
)
