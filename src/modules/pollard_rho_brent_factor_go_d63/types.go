package mod_pollard_rho_brent_factor_go_d63

type PrimeFactor struct {
	Prime        uint64
	Multiplicity int
}

type Factorization struct {
	Value   uint64
	Factors []PrimeFactor
}

type ModuleMeta struct {
	Slug    string
	Version int
}
