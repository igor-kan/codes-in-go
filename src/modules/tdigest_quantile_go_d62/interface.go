package mod_tdigest_quantile_go_d62

type DigestSketch interface {
	Add(x float64)
	Quantile(q float64) float64
	Count() int64
	Min() float64
	Max() float64
}

type TaggedComponent interface {
	ModuleSlug() string
}
