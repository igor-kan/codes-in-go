package mod_duval_lyndon_factor_go_d63

type LyndonFactorizer interface {
	Factorize(s string) []LyndonFactor
}

type TaggedComponent interface {
	ModuleSlug() string
}
