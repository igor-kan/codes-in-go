package mod_rendezvous_hrw_hash_go_d63

type PlacementRing interface {
	Select(key string) RendezvousPick
	TopN(key string, n int) []RendezvousPick
}

type TaggedComponent interface {
	ModuleSlug() string
}
