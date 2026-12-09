package mod_rabin_karp_roll_go_d68

import "errors"

var (
	ErrRabinKarpInvalid   = errors.New("rabin_karp_roll_go_d68: invalid argument")
	ErrRabinKarpBounds    = errors.New("rabin_karp_roll_go_d68: index out of bounds")
	ErrRabinKarpEmpty     = errors.New("rabin_karp_roll_go_d68: empty input")
	ErrRabinKarpInvariant = errors.New("rabin_karp_roll_go_d68: invariant violated")
)
