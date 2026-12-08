package mod_reed_solomon_erasures_go_d66

type RsLayout struct {
    N int
    K int
}

type RsCodeword struct {
    Symbols []uint8
}

type ModuleMeta struct {
	Slug    string
	Version int
}
