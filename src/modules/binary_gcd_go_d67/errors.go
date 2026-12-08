package mod_binary_gcd_go_d67

import "errors"

var (
	ErrBinaryGcdInvalid   = errors.New("binary_gcd_go_d67: invalid argument")
	ErrBinaryGcdBounds    = errors.New("binary_gcd_go_d67: index out of bounds")
	ErrBinaryGcdEmpty     = errors.New("binary_gcd_go_d67: empty input")
	ErrBinaryGcdInvariant = errors.New("binary_gcd_go_d67: invariant violated")
)
