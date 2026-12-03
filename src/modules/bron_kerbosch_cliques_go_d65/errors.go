package mod_bron_kerbosch_cliques_go_d65

import "errors"

var (
	ErrBKCliqueInvalid   = errors.New("bron_kerbosch_cliques_go_d65: invalid argument")
	ErrBKCliqueBounds    = errors.New("bron_kerbosch_cliques_go_d65: index out of bounds")
	ErrBKCliqueEmpty     = errors.New("bron_kerbosch_cliques_go_d65: empty input")
	ErrBKCliqueInvariant = errors.New("bron_kerbosch_cliques_go_d65: invariant violated")
)
