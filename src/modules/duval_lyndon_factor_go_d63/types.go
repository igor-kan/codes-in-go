package mod_duval_lyndon_factor_go_d63

type LyndonFactor struct {
	Word  string
	Start int
	End   int
}

type LyndonReport struct {
	Input   string
	Factors []LyndonFactor
}

type ModuleMeta struct {
	Slug    string
	Version int
}
