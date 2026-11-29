package mod_critbit_tree_go_d62

type PrefixIndex interface {
	Put(key string, val int64) bool
	Get(key string) (int64, bool)
	WithPrefix(prefix string) []PrefixMatch
	Size() int
}

type TaggedComponent interface {
	ModuleSlug() string
}
