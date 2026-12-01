package mod_lempel_ziv76_factor_go_d64

type LZFactorizer interface {
    Factor(input string) LZReport
}

type TaggedComponent interface {
	ModuleSlug() string
}
