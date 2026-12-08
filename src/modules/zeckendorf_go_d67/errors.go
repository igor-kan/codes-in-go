package mod_zeckendorf_go_d67

import "errors"

var (
	ErrZeckendorfInvalid   = errors.New("zeckendorf_go_d67: invalid argument")
	ErrZeckendorfBounds    = errors.New("zeckendorf_go_d67: index out of bounds")
	ErrZeckendorfEmpty     = errors.New("zeckendorf_go_d67: empty input")
	ErrZeckendorfInvariant = errors.New("zeckendorf_go_d67: invariant violated")
)
