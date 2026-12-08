package mod_binary_gcd_go_d67

type GcdComputer interface {
	Gcd(a int64, b int64) int64
}

type TaggedComponent interface {
	ModuleSlug() string
}
