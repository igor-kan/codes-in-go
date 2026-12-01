package mod_andrew_monotone_hull_go_d64

import "errors"

var (
	ErrHullInvalid   = errors.New("andrew_monotone_hull_go_d64: invalid argument")
	ErrHullBounds    = errors.New("andrew_monotone_hull_go_d64: index out of bounds")
	ErrHullEmpty     = errors.New("andrew_monotone_hull_go_d64: empty input")
	ErrHullInvariant = errors.New("andrew_monotone_hull_go_d64: invariant violated")
)
