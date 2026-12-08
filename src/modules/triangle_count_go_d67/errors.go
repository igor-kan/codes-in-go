package mod_triangle_count_go_d67

import "errors"

var (
	ErrTriangleInvalid   = errors.New("triangle_count_go_d67: invalid argument")
	ErrTriangleBounds    = errors.New("triangle_count_go_d67: index out of bounds")
	ErrTriangleEmpty     = errors.New("triangle_count_go_d67: empty input")
	ErrTriangleInvariant = errors.New("triangle_count_go_d67: invariant violated")
)
