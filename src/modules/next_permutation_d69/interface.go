package mod_next_permutation_d69

type PermutationStepper interface {
    NextPermutation(values []int64) PermutationStep
}

type TaggedComponent interface {
	ModuleSlug() string
}
