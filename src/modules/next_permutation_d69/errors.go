package mod_next_permutation_d69

import "errors"

var (
	ErrNextPermInvalid   = errors.New("next_permutation_d69: invalid argument")
	ErrNextPermBounds    = errors.New("next_permutation_d69: index out of bounds")
	ErrNextPermEmpty     = errors.New("next_permutation_d69: empty input")
	ErrNextPermInvariant = errors.New("next_permutation_d69: invariant violated")
)
