package mod_gray_code_d69

import "errors"

var (
	ErrGrayCodeInvalid   = errors.New("gray_code_d69: invalid argument")
	ErrGrayCodeBounds    = errors.New("gray_code_d69: index out of bounds")
	ErrGrayCodeEmpty     = errors.New("gray_code_d69: empty input")
	ErrGrayCodeInvariant = errors.New("gray_code_d69: invariant violated")
)
