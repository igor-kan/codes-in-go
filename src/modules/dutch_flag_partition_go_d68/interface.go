package mod_dutch_flag_partition_go_d68

type ThreeWayPartitioner interface {
	DutchPartition(values []int64, pivot int64) PartitionBounds
}

type TaggedComponent interface {
	ModuleSlug() string
}
