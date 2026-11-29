package mod_critbit_tree_go_d62

import "errors"

var (
	ErrCritBitInvalid   = errors.New("critbit_tree_go_d62: invalid argument")
	ErrCritBitBounds    = errors.New("critbit_tree_go_d62: index out of bounds")
	ErrCritBitEmpty     = errors.New("critbit_tree_go_d62: empty input")
	ErrCritBitInvariant = errors.New("critbit_tree_go_d62: invariant violated")
)
