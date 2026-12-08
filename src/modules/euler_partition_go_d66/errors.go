package mod_euler_partition_go_d66

import "errors"

var (
	ErrPartInvalid   = errors.New("euler_partition_go_d66: invalid argument")
	ErrPartBounds    = errors.New("euler_partition_go_d66: index out of bounds")
	ErrPartEmpty     = errors.New("euler_partition_go_d66: empty input")
	ErrPartInvariant = errors.New("euler_partition_go_d66: invariant violated")
)
