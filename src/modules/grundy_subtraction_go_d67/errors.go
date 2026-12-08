package mod_grundy_subtraction_go_d67

import "errors"

var (
	ErrGrundyInvalid   = errors.New("grundy_subtraction_go_d67: invalid argument")
	ErrGrundyBounds    = errors.New("grundy_subtraction_go_d67: index out of bounds")
	ErrGrundyEmpty     = errors.New("grundy_subtraction_go_d67: empty input")
	ErrGrundyInvariant = errors.New("grundy_subtraction_go_d67: invariant violated")
)
