package mod_dominator_tree_go_d65

import "errors"

var (
	ErrDomTreeInvalid   = errors.New("dominator_tree_go_d65: invalid argument")
	ErrDomTreeBounds    = errors.New("dominator_tree_go_d65: index out of bounds")
	ErrDomTreeEmpty     = errors.New("dominator_tree_go_d65: empty input")
	ErrDomTreeInvariant = errors.New("dominator_tree_go_d65: invariant violated")
)
