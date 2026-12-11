package mod_extended_gcd_d69

type BezoutSolver interface {
    ExtendedGCD(a int64, b int64) GCDResult
}

type TaggedComponent interface {
	ModuleSlug() string
}
