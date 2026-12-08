package mod_sutherland_hodgman_go_d67

import "errors"

var (
	ErrSutherlandInvalid   = errors.New("sutherland_hodgman_go_d67: invalid argument")
	ErrSutherlandBounds    = errors.New("sutherland_hodgman_go_d67: index out of bounds")
	ErrSutherlandEmpty     = errors.New("sutherland_hodgman_go_d67: empty input")
	ErrSutherlandInvariant = errors.New("sutherland_hodgman_go_d67: invariant violated")
)
