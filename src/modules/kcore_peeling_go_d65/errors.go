package mod_kcore_peeling_go_d65

import "errors"

var (
	ErrKCoreInvalid   = errors.New("kcore_peeling_go_d65: invalid argument")
	ErrKCoreBounds    = errors.New("kcore_peeling_go_d65: index out of bounds")
	ErrKCoreEmpty     = errors.New("kcore_peeling_go_d65: empty input")
	ErrKCoreInvariant = errors.New("kcore_peeling_go_d65: invariant violated")
)
