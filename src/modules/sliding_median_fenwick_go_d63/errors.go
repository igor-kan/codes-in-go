package mod_sliding_median_fenwick_go_d63

import "errors"

var (
	ErrSlideMedInvalid   = errors.New("sliding_median_fenwick_go_d63: invalid argument")
	ErrSlideMedBounds    = errors.New("sliding_median_fenwick_go_d63: index out of bounds")
	ErrSlideMedEmpty     = errors.New("sliding_median_fenwick_go_d63: empty input")
	ErrSlideMedInvariant = errors.New("sliding_median_fenwick_go_d63: invariant violated")
)
