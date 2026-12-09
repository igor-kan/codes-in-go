package mod_rabin_karp_roll_go_d68

type SubstringMatcher interface {
	FindAllOccurrences(text string, pattern string) MatchList
}

type TaggedComponent interface {
	ModuleSlug() string
}
