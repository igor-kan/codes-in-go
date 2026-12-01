package mod_burrows_wheeler_codec_go_d64

import "errors"

var (
	ErrBWTInvalid   = errors.New("burrows_wheeler_codec_go_d64: invalid argument")
	ErrBWTBounds    = errors.New("burrows_wheeler_codec_go_d64: index out of bounds")
	ErrBWTEmpty     = errors.New("burrows_wheeler_codec_go_d64: empty input")
	ErrBWTInvariant = errors.New("burrows_wheeler_codec_go_d64: invariant violated")
)
