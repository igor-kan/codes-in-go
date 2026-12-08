package mod_isap_max_flow_go_d66

import "errors"

var (
	ErrIsapInvalid   = errors.New("isap_max_flow_go_d66: invalid argument")
	ErrIsapBounds    = errors.New("isap_max_flow_go_d66: index out of bounds")
	ErrIsapEmpty     = errors.New("isap_max_flow_go_d66: empty input")
	ErrIsapInvariant = errors.New("isap_max_flow_go_d66: invariant violated")
)
