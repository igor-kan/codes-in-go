package mod_hunt_szymanski_lcs_go_d64

type LCSMatcher interface {
    Longest(a, b []int64) LCSResult
}

type TaggedComponent interface {
	ModuleSlug() string
}
