package mod_pollard_rho_brent_factor_go_d63

type IntegerFactorizer interface {
	Factorize(n uint64) ([]PrimeFactor, error)
}

type TaggedComponent interface {
	ModuleSlug() string
}
