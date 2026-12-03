package mod_persistent_segtree_go_d65

import "errors"

var (
	ErrPSTSegInvalid   = errors.New("persistent_segtree_go_d65: invalid argument")
	ErrPSTSegBounds    = errors.New("persistent_segtree_go_d65: index out of bounds")
	ErrPSTSegEmpty     = errors.New("persistent_segtree_go_d65: empty input")
	ErrPSTSegInvariant = errors.New("persistent_segtree_go_d65: invariant violated")
)
