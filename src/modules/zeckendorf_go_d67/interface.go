package mod_zeckendorf_go_d67

type FibonacciNumeral interface {
	Represent(n int64) ZeckendorfForm
}

type TaggedComponent interface {
	ModuleSlug() string
}
