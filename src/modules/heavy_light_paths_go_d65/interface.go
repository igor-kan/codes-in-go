package mod_heavy_light_paths_go_d65

type PathSumQuery interface {
    PathSum(u, v int) int64
    SubtreeSum(u int) int64
}

type TaggedComponent interface {
	ModuleSlug() string
}
