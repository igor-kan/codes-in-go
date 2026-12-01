package mod_hunt_szymanski_lcs_go_d64

import "errors"

var (
	ErrHuntInvalid   = errors.New("hunt_szymanski_lcs_go_d64: invalid argument")
	ErrHuntBounds    = errors.New("hunt_szymanski_lcs_go_d64: index out of bounds")
	ErrHuntEmpty     = errors.New("hunt_szymanski_lcs_go_d64: empty input")
	ErrHuntInvariant = errors.New("hunt_szymanski_lcs_go_d64: invariant violated")
)
