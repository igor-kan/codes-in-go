package mod_ternary_search_d69

import "errors"

var (
	ErrTernaryInvalid   = errors.New("ternary_search_d69: invalid argument")
	ErrTernaryBounds    = errors.New("ternary_search_d69: index out of bounds")
	ErrTernaryEmpty     = errors.New("ternary_search_d69: empty input")
	ErrTernaryInvariant = errors.New("ternary_search_d69: invariant violated")
)
