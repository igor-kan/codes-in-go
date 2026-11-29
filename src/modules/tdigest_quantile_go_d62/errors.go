package mod_tdigest_quantile_go_d62

import "errors"

var (
	ErrTDigestInvalid   = errors.New("tdigest_quantile_go_d62: invalid argument")
	ErrTDigestBounds    = errors.New("tdigest_quantile_go_d62: index out of bounds")
	ErrTDigestEmpty     = errors.New("tdigest_quantile_go_d62: empty input")
	ErrTDigestInvariant = errors.New("tdigest_quantile_go_d62: invariant violated")
)
