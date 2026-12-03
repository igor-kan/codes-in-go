package mod_heavy_light_paths_go_d65

import "errors"

var (
	ErrHLDInvalid   = errors.New("heavy_light_paths_go_d65: invalid argument")
	ErrHLDBounds    = errors.New("heavy_light_paths_go_d65: index out of bounds")
	ErrHLDEmpty     = errors.New("heavy_light_paths_go_d65: empty input")
	ErrHLDInvariant = errors.New("heavy_light_paths_go_d65: invariant violated")
)
