package mod_pollard_rho_brent_factor_go_d63

import "errors"

var (
	ErrPollardInvalid   = errors.New("pollard_rho_brent_factor_go_d63: invalid argument")
	ErrPollardBounds    = errors.New("pollard_rho_brent_factor_go_d63: index out of bounds")
	ErrPollardEmpty     = errors.New("pollard_rho_brent_factor_go_d63: empty input")
	ErrPollardInvariant = errors.New("pollard_rho_brent_factor_go_d63: invariant violated")
)
