package mod_stirling_bell_go_d66

type CombinatorialCounter interface {
    SecondKind(n int, k int) int64
    FirstKind(n int, k int) int64
    Bell(n int) int64
}

type TaggedComponent interface {
	ModuleSlug() string
}
