package mod_cycle_sort_go_d67

import "errors"

var (
	ErrCycleSortInvalid   = errors.New("cycle_sort_go_d67: invalid argument")
	ErrCycleSortBounds    = errors.New("cycle_sort_go_d67: index out of bounds")
	ErrCycleSortEmpty     = errors.New("cycle_sort_go_d67: empty input")
	ErrCycleSortInvariant = errors.New("cycle_sort_go_d67: invariant violated")
)
