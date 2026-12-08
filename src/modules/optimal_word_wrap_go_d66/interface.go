package mod_optimal_word_wrap_go_d66

type WordWrapper interface {
    Wrap(lengths []int64, width int64) WrapResult
}

type TaggedComponent interface {
	ModuleSlug() string
}
