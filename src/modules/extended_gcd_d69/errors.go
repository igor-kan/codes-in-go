package mod_extended_gcd_d69

import "errors"

var (
	ErrBezoutInvalid   = errors.New("extended_gcd_d69: invalid argument")
	ErrBezoutBounds    = errors.New("extended_gcd_d69: index out of bounds")
	ErrBezoutEmpty     = errors.New("extended_gcd_d69: empty input")
	ErrBezoutInvariant = errors.New("extended_gcd_d69: invariant violated")
)
