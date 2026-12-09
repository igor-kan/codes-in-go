package mod_patience_lis_go_d68

type IncreasingSubsequence interface {
	LongestIncreasingSubsequence(values []int64) LisResult
}

type TaggedComponent interface {
	ModuleSlug() string
}
