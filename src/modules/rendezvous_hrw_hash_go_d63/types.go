package mod_rendezvous_hrw_hash_go_d63

type RendezvousPick struct {
	Node  string
	Score uint64
	Found bool
}

type PlacementReport struct {
	Key   string
	Picks []RendezvousPick
}

type ModuleMeta struct {
	Slug    string
	Version int
}
