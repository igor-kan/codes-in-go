package mod_lempel_ziv76_factor_go_d64

type LZFactor struct {
    Start int
    End   int
    Text  string
}

type LZReport struct {
    Input      string
    Factors    []LZFactor
    Complexity int
}

type ModuleMeta struct {
	Slug    string
	Version int
}
