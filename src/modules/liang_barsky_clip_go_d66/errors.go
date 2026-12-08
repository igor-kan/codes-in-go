package mod_liang_barsky_clip_go_d66

import "errors"

var (
	ErrLbInvalid   = errors.New("liang_barsky_clip_go_d66: invalid argument")
	ErrLbBounds    = errors.New("liang_barsky_clip_go_d66: index out of bounds")
	ErrLbEmpty     = errors.New("liang_barsky_clip_go_d66: empty input")
	ErrLbInvariant = errors.New("liang_barsky_clip_go_d66: invariant violated")
)
