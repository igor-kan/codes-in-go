package mod_range_coder_arith_go_d62

type CoderStats struct {
	InputBytes  int
	OutputBytes int
	Symbols     int
}

const (
	CoderEOF      = 256
	CoderAlphabet = 257
)

type ModuleMeta struct {
	Slug    string
	Version int
}
